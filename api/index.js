'use strict';
require('dotenv').config();

const express    = require('express');
const jwt        = require('jsonwebtoken');
const bcrypt     = require('bcryptjs');
const cors       = require('cors');
const helmet     = require('helmet');
const morgan     = require('morgan');
const rateLimit  = require('express-rate-limit');
const { createClient } = require('@supabase/supabase-js');

// ─── CONFIG ──────────────────────────────────────────────────────────────────
const app        = express();
const PORT       = process.env.PORT || 5000;
const JWT_SECRET = process.env.JWT_SECRET || 'lawbox_dev_secret_change_in_production';
const FRONTEND   = process.env.FRONTEND_URL || '*';

// ─── SUPABASE CLIENT ─────────────────────────────────────────────────────────
const supabase = createClient(
  process.env.SUPABASE_URL     || 'https://placeholder.supabase.co',
  process.env.SUPABASE_SERVICE_KEY || 'placeholder_key',
  { auth: { autoRefreshToken: false, persistSession: false } }
);

// ─── PLAN LIMITS ─────────────────────────────────────────────────────────────
const PLAN_LIMITS = {
  starter:    { maxAdvocates: 1,  maxCases: 50,   maxDocs: 100,  ai: false },
  pro:        { maxAdvocates: 5,  maxCases: 500,  maxDocs: 1000, ai: true  },
  enterprise: { maxAdvocates: 99, maxCases: 9999, maxDocs: 9999, ai: true  },
};

function getPlanLimits(plan) {
  return PLAN_LIMITS[(plan || 'starter').toLowerCase()] || PLAN_LIMITS.starter;
}

// ─── MIDDLEWARE ───────────────────────────────────────────────────────────────
app.use(helmet({ contentSecurityPolicy: false }));
app.use(cors({
  origin: FRONTEND === '*' ? '*' : [FRONTEND, 'http://localhost:3000'],
  credentials: true,
  methods: ['GET','POST','PUT','DELETE','PATCH','OPTIONS'],
  allowedHeaders: ['Content-Type','Authorization'],
}));
app.use(express.json({ limit: '10mb' }));
app.use(express.urlencoded({ extended: true }));
app.use(morgan('dev'));

// Rate limiting
const limiter = rateLimit({ windowMs: 15 * 60 * 1000, max: 200, message: { success: false, error: 'Too many requests. Please try again later.' } });
const authLimiter = rateLimit({ windowMs: 15 * 60 * 1000, max: 20, message: { success: false, error: 'Too many login attempts. Please wait 15 minutes.' } });
app.use('/api/', limiter);
app.use('/api/auth/login', authLimiter);

// ─── AUTH HELPERS ─────────────────────────────────────────────────────────────
const signToken = (user) =>
  jwt.sign({ id: user.id, role: user.role, chamber_id: user.chamber_id }, JWT_SECRET, { expiresIn: '7d' });

const protect = async (req, res, next) => {
  const auth = req.headers.authorization;
  if (!auth?.startsWith('Bearer '))
    return res.status(401).json({ success: false, error: 'No token. Please log in.' });
  try {
    const decoded = jwt.verify(auth.split(' ')[1], JWT_SECRET);
    const { data: user, error } = await supabase
      .from('users').select('*').eq('id', decoded.id).eq('is_active', true).single();
    if (error || !user)
      return res.status(401).json({ success: false, error: 'User not found or inactive.' });

    // Check chamber subscription
    if (user.chamber_id) {
      const { data: chamber } = await supabase.from('chambers').select('*').eq('id', user.chamber_id).single();
      if (chamber?.suspended)
        return res.status(403).json({ success: false, error: '⛔ Chamber suspended. Contact support.' });
      if (chamber?.paid_until && new Date(chamber.paid_until) < new Date() && user.role !== 'admin')
        return res.status(403).json({ success: false, error: '⏰ Subscription expired. Please renew.' });
      req.chamber = chamber;
    }

    req.user = user;
    next();
  } catch (e) {
    return res.status(401).json({ success: false, error: 'Invalid or expired token.' });
  }
};

const authorize = (...roles) => (req, res, next) => {
  if (!roles.includes(req.user.role))
    return res.status(403).json({ success: false, error: `Role '${req.user.role}' is not authorized for this action.` });
  next();
};

const safeUser = (u) => ({
  id: u.id, name: u.name, email: u.email, role: u.role,
  phone: u.phone, bar_id: u.bar_id, is_active: u.is_active,
  chamber_id: u.chamber_id, created_at: u.created_at, last_login: u.last_login,
});

// helper — generate case/invoice numbers
const genCaseNumber = (count) => `LB-${new Date().getFullYear()}-${String(count + 1).padStart(4, '0')}`;
const genInvNumber  = (count) => `INV-${new Date().getFullYear()}-${String(count + 1).padStart(4, '0')}`;

// ═════════════════════════════════════════════════════════════════════════════
// ROUTES
// ═════════════════════════════════════════════════════════════════════════════

// ── Health ────────────────────────────────────────────────────────────────────
app.get('/', (req, res) => res.json({ success: true, message: '⚖ LawBox API is running 🟢', version: '2.0.0', docs: '/api/health' }));

app.get('/api/health', async (req, res) => {
  const { count: users }    = await supabase.from('users').select('*', { count: 'exact', head: true });
  const { count: cases }    = await supabase.from('cases').select('*', { count: 'exact', head: true });
  const { count: chambers } = await supabase.from('chambers').select('*', { count: 'exact', head: true });
  res.json({
    success: true, message: 'LawBox API is running 🟢',
    version: '2.0.0', environment: process.env.NODE_ENV || 'development',
    timestamp: new Date().toISOString(),
    database: 'Supabase (PostgreSQL)',
    stats: { users: users || 0, cases: cases || 0, chambers: chambers || 0 },
  });
});

// ── AUTH ──────────────────────────────────────────────────────────────────────
app.post('/api/auth/login', async (req, res) => {
  const { email, password } = req.body;
  if (!email || !password)
    return res.status(400).json({ success: false, error: 'Email and password are required.' });

  const { data: user, error } = await supabase
    .from('users').select('*').eq('email', email.toLowerCase()).single();

  if (error || !user)
    return res.status(401).json({ success: false, error: 'Invalid email or password.' });

  const match = await bcrypt.compare(password, user.password);
  if (!match)
    return res.status(401).json({ success: false, error: 'Invalid email or password.' });

  if (!user.is_active)
    return res.status(401).json({ success: false, error: 'Account deactivated. Contact admin.' });

  // Check chamber subscription
  if (user.chamber_id) {
    const { data: chamber } = await supabase.from('chambers').select('*').eq('id', user.chamber_id).single();
    if (chamber?.suspended)
      return res.status(403).json({ success: false, error: '⛔ Your chamber is suspended. Please contact support.' });
    if (chamber?.paid_until && new Date(chamber.paid_until) < new Date() && user.role !== 'admin')
      return res.status(403).json({ success: false, error: '⏰ Subscription expired. Please renew to continue.' });
  }

  // Update last login
  await supabase.from('users').update({ last_login: new Date().toISOString() }).eq('id', user.id);

  res.json({ success: true, token: signToken(user), data: safeUser(user) });
});

app.get('/api/auth/me', protect, (req, res) =>
  res.json({ success: true, data: safeUser(req.user) }));

app.put('/api/auth/profile', protect, async (req, res) => {
  const { name, phone, bar_id } = req.body;
  const updates = {};
  if (name) updates.name = name;
  if (phone !== undefined) updates.phone = phone;
  if (bar_id !== undefined) updates.bar_id = bar_id;
  const { data, error } = await supabase.from('users').update(updates).eq('id', req.user.id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data: safeUser(data) });
});

app.put('/api/auth/password', protect, async (req, res) => {
  const { currentPassword, newPassword } = req.body;
  const { data: user } = await supabase.from('users').select('password').eq('id', req.user.id).single();
  if (!(await bcrypt.compare(currentPassword, user.password)))
    return res.status(401).json({ success: false, error: 'Current password is incorrect.' });
  if (!newPassword || newPassword.length < 6)
    return res.status(400).json({ success: false, error: 'New password must be at least 6 characters.' });
  const hashed = await bcrypt.hash(newPassword, 10);
  await supabase.from('users').update({ password: hashed }).eq('id', req.user.id);
  res.json({ success: true, message: 'Password updated successfully.' });
});

app.post('/api/auth/forgot-password', async (req, res) => {
  const { email, securityAnswer, newPassword } = req.body;
  if (!email) return res.status(400).json({ success: false, error: 'Email required.' });
  const { data: user } = await supabase.from('users').select('*').eq('email', email.toLowerCase()).single();
  if (!user) return res.status(404).json({ success: false, error: 'No account found with this email.' });

  // Step 1: just verify email exists
  if (!securityAnswer) {
    return res.json({ success: true, data: { question: user.security_question || "What is your answer? (default: lawbox)", name: user.name } });
  }
  // Step 2: verify answer + reset password
  const storedAnswer = (user.security_answer || 'lawbox').toLowerCase().trim();
  if (securityAnswer.toLowerCase().trim() !== storedAnswer)
    return res.status(401).json({ success: false, error: 'Incorrect security answer.' });
  if (!newPassword || newPassword.length < 6)
    return res.status(400).json({ success: false, error: 'New password must be at least 6 characters.' });
  const hashed = await bcrypt.hash(newPassword, 10);
  await supabase.from('users').update({ password: hashed }).eq('id', user.id);
  res.json({ success: true, message: 'Password reset successfully. You can now log in.' });
});

// ── USERS ─────────────────────────────────────────────────────────────────────
app.get('/api/users', protect, authorize('admin'), async (req, res) => {
  const { data, error } = await supabase.from('users')
    .select('*').eq('chamber_id', req.user.chamber_id).order('created_at');
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, count: data.length, data: data.map(safeUser) });
});

app.post('/api/users', protect, authorize('admin'), async (req, res) => {
  const { name, email, password, role, phone, bar_id, security_answer } = req.body;
  if (!name || !email || !password)
    return res.status(400).json({ success: false, error: 'Name, email and password are required.' });

  // Check advocate limit
  if (role === 'advocate' || role === 'admin') {
    const { count } = await supabase.from('users')
      .select('*', { count: 'exact', head: true })
      .eq('chamber_id', req.user.chamber_id)
      .in('role', ['admin', 'advocate']);
    const limits = getPlanLimits(req.chamber?.plan);
    const maxAdv = req.chamber?.max_advocates_override || limits.maxAdvocates;
    if (count >= maxAdv)
      return res.status(403).json({ success: false, error: `Advocate limit reached (${maxAdv}). Upgrade your plan.` });
  }

  const { data: existing } = await supabase.from('users').select('id').eq('email', email.toLowerCase()).single();
  if (existing) return res.status(400).json({ success: false, error: 'Email already registered.' });

  const hashed = await bcrypt.hash(password, 10);
  const { data, error } = await supabase.from('users').insert({
    name, email: email.toLowerCase(), password: hashed,
    role: role || 'clerk', phone: phone || '', bar_id: bar_id || '',
    security_answer: security_answer || 'lawbox',
    chamber_id: req.user.chamber_id, is_active: true,
  }).select().single();

  if (error) return res.status(400).json({ success: false, error: error.message });
  res.status(201).json({ success: true, data: safeUser(data) });
});

app.put('/api/users/:id', protect, authorize('admin'), async (req, res) => {
  const { name, phone, role, bar_id, is_active } = req.body;
  const updates = {};
  if (name) updates.name = name;
  if (phone !== undefined) updates.phone = phone;
  if (role) updates.role = role;
  if (bar_id !== undefined) updates.bar_id = bar_id;
  if (is_active !== undefined) updates.is_active = is_active;
  const { data, error } = await supabase.from('users').update(updates).eq('id', req.params.id)
    .eq('chamber_id', req.user.chamber_id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data: safeUser(data) });
});

app.delete('/api/users/:id', protect, authorize('admin'), async (req, res) => {
  if (req.params.id === req.user.id)
    return res.status(400).json({ success: false, error: 'Cannot delete your own account.' });
  const { error } = await supabase.from('users').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'User deleted.' });
});

// ── CLIENTS ───────────────────────────────────────────────────────────────────
app.get('/api/clients', protect, async (req, res) => {
  const { q, type } = req.query;
  let query = supabase.from('clients').select('*').eq('chamber_id', req.user.chamber_id).order('name');
  if (type) query = query.eq('type', type);
  const { data, error } = await query;
  if (error) return res.status(400).json({ success: false, error: error.message });
  const filtered = q ? data.filter(c =>
    c.name.toLowerCase().includes(q.toLowerCase()) ||
    c.phone?.includes(q) || c.email?.toLowerCase().includes(q.toLowerCase())
  ) : data;
  res.json({ success: true, count: filtered.length, data: filtered });
});

app.post('/api/clients', protect, async (req, res) => {
  const { name, phone, email, nid, address, district, type, notes } = req.body;
  if (!name) return res.status(400).json({ success: false, error: 'Client name is required.' });
  const { data, error } = await supabase.from('clients').insert({
    name, phone: phone||'', email: email||'', nid: nid||'',
    address: address||'', district: district||'',
    type: type||'Individual', notes: notes||'',
    chamber_id: req.user.chamber_id, created_by: req.user.id, is_active: true,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.status(201).json({ success: true, data });
});

app.get('/api/clients/:id', protect, async (req, res) => {
  const { data: client, error } = await supabase.from('clients').select('*').eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).single();
  if (error || !client) return res.status(404).json({ success: false, error: 'Client not found.' });
  const { data: cases } = await supabase.from('cases').select('*').eq('client_id', client.id);
  res.json({ success: true, data: { ...client, cases: cases || [] } });
});

app.put('/api/clients/:id', protect, async (req, res) => {
  const { data, error } = await supabase.from('clients').update(req.body).eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

app.delete('/api/clients/:id', protect, authorize('admin', 'advocate'), async (req, res) => {
  const { error } = await supabase.from('clients').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'Client deleted.' });
});

// ── CASES ─────────────────────────────────────────────────────────────────────
app.get('/api/cases', protect, async (req, res) => {
  const { q, status, type, priority, client_id } = req.query;
  let query = supabase.from('cases')
    .select('*, clients(name, phone, email), users!cases_lead_lawyer_fkey(name, email, role)')
    .eq('chamber_id', req.user.chamber_id).order('created_at', { ascending: false });
  if (status)    query = query.eq('status', status);
  if (type)      query = query.eq('type', type);
  if (priority)  query = query.eq('priority', priority);
  if (client_id) query = query.eq('client_id', client_id);
  const { data, error } = await query;
  if (error) return res.status(400).json({ success: false, error: error.message });
  const filtered = q ? data.filter(c =>
    c.title.toLowerCase().includes(q.toLowerCase()) ||
    c.case_number?.includes(q) || c.court?.toLowerCase().includes(q.toLowerCase())
  ) : data;
  res.json({ success: true, count: filtered.length, data: filtered });
});

app.post('/api/cases', protect, authorize('admin', 'advocate'), async (req, res) => {
  const { title, client_id, type, court, judge, status, priority, lead_lawyer, filed_date, next_hearing, description, tags } = req.body;
  if (!title || !client_id || !type || !court)
    return res.status(400).json({ success: false, error: 'Title, client, type, and court are required.' });

  // Check case limit
  const { count } = await supabase.from('cases').select('*', { count: 'exact', head: true }).eq('chamber_id', req.user.chamber_id);
  const limits = getPlanLimits(req.chamber?.plan);
  const maxCases = req.chamber?.max_cases_override || limits.maxCases;
  if (count >= maxCases)
    return res.status(403).json({ success: false, error: `Case limit reached (${maxCases}). Upgrade your plan.` });

  const case_number = genCaseNumber(count);
  const { data, error } = await supabase.from('cases').insert({
    title, client_id, type, court, judge: judge||'',
    status: status||'active', priority: priority||'medium',
    lead_lawyer: lead_lawyer||req.user.id,
    case_number, filed_date: filed_date||null,
    next_hearing: next_hearing||null,
    description: description||'', tags: tags||[],
    chamber_id: req.user.chamber_id, created_by: req.user.id,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.status(201).json({ success: true, data });
});

app.get('/api/cases/:id', protect, async (req, res) => {
  const { data: c, error } = await supabase.from('cases').select('*, clients(*)')
    .eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).single();
  if (error || !c) return res.status(404).json({ success: false, error: 'Case not found.' });
  const [{ data: hearings }, { data: documents }, { data: invoices }] = await Promise.all([
    supabase.from('hearings').select('*').eq('case_id', c.id).order('date'),
    supabase.from('documents').select('*').eq('case_id', c.id),
    supabase.from('invoices').select('*').eq('case_id', c.id),
  ]);
  res.json({ success: true, data: { ...c, hearings: hearings||[], documents: documents||[], invoices: invoices||[] } });
});

app.put('/api/cases/:id', protect, authorize('admin', 'advocate'), async (req, res) => {
  const { data, error } = await supabase.from('cases')
    .update({ ...req.body, updated_at: new Date().toISOString() })
    .eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

app.delete('/api/cases/:id', protect, authorize('admin'), async (req, res) => {
  const { error } = await supabase.from('cases').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'Case deleted.' });
});

// ── HEARINGS ──────────────────────────────────────────────────────────────────
app.get('/api/hearings', protect, async (req, res) => {
  const { case_id, status, date, upcoming } = req.query;
  let query = supabase.from('hearings').select('*, cases(title, case_number, court)')
    .eq('chamber_id', req.user.chamber_id).order('date');
  if (case_id)  query = query.eq('case_id', case_id);
  if (status)   query = query.eq('status', status);
  if (date)     query = query.eq('date', date);
  if (upcoming) query = query.gte('date', new Date().toISOString().split('T')[0]).eq('status', 'Scheduled');
  const { data, error } = await query;
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, count: data.length, data });
});

app.post('/api/hearings', protect, async (req, res) => {
  const { case_id, title, date, time, court, room, type, purpose, notes } = req.body;
  if (!case_id || !date) return res.status(400).json({ success: false, error: 'case_id and date are required.' });
  const { data, error } = await supabase.from('hearings').insert({
    case_id, title: title||'Hearing', date, time: time||'', court: court||'',
    room: room||'', type: type||'Hearing', purpose: purpose||'Hearing',
    status: 'Scheduled', notes: notes||'',
    chamber_id: req.user.chamber_id, created_by: req.user.id,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  // Update case next_hearing
  await supabase.from('cases').update({ next_hearing: date, updated_at: new Date().toISOString() })
    .eq('id', case_id).lt('next_hearing', date).or('next_hearing.is.null');
  res.status(201).json({ success: true, data });
});

app.put('/api/hearings/:id', protect, async (req, res) => {
  const { data, error } = await supabase.from('hearings').update(req.body)
    .eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

app.delete('/api/hearings/:id', protect, authorize('admin', 'advocate'), async (req, res) => {
  const { error } = await supabase.from('hearings').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'Hearing deleted.' });
});

// ── DOCUMENTS ─────────────────────────────────────────────────────────────────
app.get('/api/documents', protect, async (req, res) => {
  const { case_id, type } = req.query;
  let query = supabase.from('documents').select('*').eq('chamber_id', req.user.chamber_id).order('created_at', { ascending: false });
  if (case_id) query = query.eq('case_id', case_id);
  if (type)    query = query.eq('type', type);
  const { data, error } = await query;
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, count: data.length, data });
});

app.post('/api/documents', protect, async (req, res) => {
  const { case_id, name, type, description, file_size, mime_type } = req.body;
  if (!name) return res.status(400).json({ success: false, error: 'Document name is required.' });
  const { data, error } = await supabase.from('documents').insert({
    case_id: case_id||null, name, type: type||'Other',
    description: description||'', file_size: file_size||0,
    mime_type: mime_type||'application/pdf',
    chamber_id: req.user.chamber_id, uploaded_by: req.user.id,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.status(201).json({ success: true, data });
});

app.post('/api/documents/generate', protect, async (req, res) => {
  const { template_type, fields, case_id } = req.body;
  if (!template_type || !fields)
    return res.status(400).json({ success: false, error: 'template_type and fields are required.' });

  const today = new Date().toLocaleDateString('en-GB', { day: '2-digit', month: 'long', year: 'numeric' });
  let content = '';

  const templates = {
    'Legal Notice': () => `LEGAL NOTICE\n${'─'.repeat(60)}\nDate: ${today}\n\nTo,\n${fields.respondentName||'[Recipient]'}\n${fields.respondentAddress||'[Address]'}\n\nSub: ${fields.subject||'[Subject]'}\n\nUnder instruction from my client ${fields.clientName||'[Client]'}, I hereby serve this legal notice:\n\n${fields.details||'[Details of claim]'}\n\nYou are called upon to comply within ${fields.deadline||'15'} days, failing which legal proceedings shall be initiated.\n\nYours faithfully,\n${fields.advocateName||'[Advocate Name]'}\nAdvocate`,
    'Bail Petition': () => `IN THE ${(fields.court||'[COURT]').toUpperCase()}\n\nCase No.: ${fields.caseNo||'[Case No.]'}\n\nPETITION FOR BAIL\n\nThe petitioner ${fields.accusedName||'[Accused]'} was arrested for ${fields.offence||'[Offence]'}.\n\nGrounds:\n${fields.grounds||'(a) No prior criminal record\n(b) Permanent resident\n(c) Will not flee or tamper evidence'}\n\nPRAYER: Enlarge petitioner on bail.\n\nDate: ${today}\n${fields.advocateName||'[Advocate]'}`,
    'Vakalatnama': () => `VAKALATNAMA\n\nI, ${fields.clientName||'[Client]'}, do appoint ${fields.advocateName||'[Advocate]'} to appear in Case No. ${fields.caseNo||'[Case No.]'} in ${fields.court||'[Court]'}.\n\nDate: ${today}\n\nSignature: _______________\n${fields.clientName||'[Client Name]'}`,
    'Plaint': () => `IN THE ${(fields.court||'[COURT]').toUpperCase()}\n\n${fields.plaintiffName||'[Plaintiff]'} ... Plaintiff\nvs\n${fields.defendantName||'[Defendant]'} ... Defendant\n\nFACTS:\n${fields.facts||'[State facts]'}\n\nRELIEF SOUGHT:\n${fields.reliefSought||'Decree in favour of plaintiff with costs.'}\n\nDate: ${today}\n${fields.advocateName||'[Advocate]'}`,
  };

  content = (templates[template_type] || (() => `[${template_type}]\nDate: ${today}\n${JSON.stringify(fields, null, 2)}`))();

  const { data, error } = await supabase.from('documents').insert({
    case_id: case_id||null,
    name: `${template_type.replace(/\s+/g, '-')}_${Date.now()}.txt`,
    type: template_type, description: `Generated ${template_type}`,
    is_generated: true, generated_content: content,
    file_size: content.length, mime_type: 'text/plain',
    chamber_id: req.user.chamber_id, uploaded_by: req.user.id,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

app.delete('/api/documents/:id', protect, async (req, res) => {
  const { error } = await supabase.from('documents').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'Document deleted.' });
});

// ── BILLING ───────────────────────────────────────────────────────────────────
app.get('/api/billing', protect, async (req, res) => {
  const { client_id, status, case_id } = req.query;
  let query = supabase.from('invoices')
    .select('*, clients(name, phone), cases(title, case_number)')
    .eq('chamber_id', req.user.chamber_id).order('created_at', { ascending: false });
  if (client_id) query = query.eq('client_id', client_id);
  if (case_id)   query = query.eq('case_id', case_id);
  if (status)    query = query.eq('status', status);
  const { data, error } = await query;
  if (error) return res.status(400).json({ success: false, error: error.message });
  const stats = {
    totalBilled:  data.reduce((a, i) => a + parseFloat(i.amount||0), 0),
    totalPaid:    data.reduce((a, i) => a + parseFloat(i.paid||0), 0),
    totalDue:     data.reduce((a, i) => a + (parseFloat(i.amount||0) - parseFloat(i.paid||0)), 0),
    pendingCount: data.filter(i => i.status === 'unpaid' || i.status === 'partial').length,
  };
  res.json({ success: true, count: data.length, data, stats });
});

app.post('/api/billing', protect, authorize('admin', 'advocate'), async (req, res) => {
  const { case_id, client_id, amount, paid, method, description, due_date, items } = req.body;
  if (!client_id || !amount)
    return res.status(400).json({ success: false, error: 'client_id and amount are required.' });
  const { count } = await supabase.from('invoices').select('*', { count: 'exact', head: true }).eq('chamber_id', req.user.chamber_id);
  const paidAmt = parseFloat(paid)||0;
  const totalAmt = parseFloat(amount);
  const { data, error } = await supabase.from('invoices').insert({
    invoice_number: genInvNumber(count),
    case_id: case_id||null, client_id,
    amount: totalAmt, paid: paidAmt, currency: 'BDT',
    description: description||'', method: method||'Cash',
    status: paidAmt >= totalAmt ? 'paid' : paidAmt > 0 ? 'partial' : 'unpaid',
    due_date: due_date||null,
    paid_date: paidAmt >= totalAmt ? new Date().toISOString().split('T')[0] : null,
    items: items||[],
    chamber_id: req.user.chamber_id, created_by: req.user.id,
  }).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.status(201).json({ success: true, data });
});

app.put('/api/billing/:id', protect, authorize('admin', 'advocate'), async (req, res) => {
  const updates = { ...req.body };
  if (updates.paid !== undefined && updates.amount !== undefined) {
    const p = parseFloat(updates.paid); const a = parseFloat(updates.amount);
    updates.status = p >= a ? 'paid' : p > 0 ? 'partial' : 'unpaid';
  }
  const { data, error } = await supabase.from('invoices').update(updates)
    .eq('id', req.params.id).eq('chamber_id', req.user.chamber_id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

app.delete('/api/billing/:id', protect, authorize('admin'), async (req, res) => {
  const { error } = await supabase.from('invoices').delete().eq('id', req.params.id).eq('chamber_id', req.user.chamber_id);
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, message: 'Invoice deleted.' });
});

// ── CHAMBERS (SaaS admin) ─────────────────────────────────────────────────────
app.get('/api/chambers', protect, authorize('admin'), async (req, res) => {
  const { data, error } = await supabase.from('chambers').select('*').order('created_at');
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, count: data.length, data });
});

app.post('/api/chambers', async (req, res) => {
  // Public endpoint — used during registration
  const { name, admin_name, email, password, phone, address, plan, security_question, security_answer, bar_id } = req.body;
  if (!name || !email || !password)
    return res.status(400).json({ success: false, error: 'Chamber name, email and password are required.' });

  // Check email not already used
  const { data: existing } = await supabase.from('users').select('id').eq('email', email.toLowerCase()).single();
  if (existing) return res.status(400).json({ success: false, error: 'Email already registered.' });

  const slug = name.toLowerCase().replace(/[^a-z0-9]/g, '-').replace(/-+/g, '-');
  const paidUntil = new Date(); paidUntil.setDate(paidUntil.getDate() + 30); // 30-day trial

  const { data: chamber, error: chamberErr } = await supabase.from('chambers').insert({
    name, slug: `${slug}-${Date.now()}`, plan: plan||'starter',
    paid_until: paidUntil.toISOString().split('T')[0],
    admin_name: admin_name||name, email, phone: phone||'', address: address||'',
  }).select().single();
  if (chamberErr) return res.status(400).json({ success: false, error: chamberErr.message });

  const hashed = await bcrypt.hash(password, 10);
  const { data: user, error: userErr } = await supabase.from('users').insert({
    chamber_id: chamber.id, name: admin_name||name,
    email: email.toLowerCase(), password: hashed, role: 'admin',
    phone: phone||'', bar_id: bar_id||'',
    security_question: security_question||'What is your answer?',
    security_answer: security_answer||'lawbox', is_active: true,
  }).select().single();
  if (userErr) return res.status(400).json({ success: false, error: userErr.message });

  res.status(201).json({ success: true, message: 'Chamber registered! 30-day free trial started.', data: { chamber, user: safeUser(user), token: signToken(user) } });
});

app.put('/api/chambers/:id', protect, authorize('admin'), async (req, res) => {
  const { data, error } = await supabase.from('chambers').update(req.body).eq('id', req.params.id).select().single();
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, data });
});

// Record subscription payment + extend paid_until
app.post('/api/chambers/:id/renew', protect, authorize('admin'), async (req, res) => {
  const { months, amount, method, reference } = req.body;
  const { data: chamber } = await supabase.from('chambers').select('*').eq('id', req.params.id).single();
  if (!chamber) return res.status(404).json({ success: false, error: 'Chamber not found.' });

  const base = chamber.paid_until && new Date(chamber.paid_until) > new Date()
    ? new Date(chamber.paid_until) : new Date();
  base.setMonth(base.getMonth() + (months||1));
  const newExpiry = base.toISOString().split('T')[0];

  await supabase.from('chambers').update({ paid_until: newExpiry, suspended: false }).eq('id', req.params.id);
  await supabase.from('subscription_payments').insert({
    chamber_id: req.params.id, amount: amount||0, plan: chamber.plan,
    months: months||1, method: method||'', reference: reference||'',
    valid_from: new Date().toISOString().split('T')[0],
    valid_until: newExpiry, recorded_by: req.user.id,
  });
  res.json({ success: true, message: `Renewed until ${newExpiry}`, paid_until: newExpiry });
});

// ── DASHBOARD ─────────────────────────────────────────────────────────────────
app.get('/api/dashboard', protect, async (req, res) => {
  const today = new Date().toISOString().split('T')[0];
  const cid = req.user.chamber_id;

  const [
    { count: totalCases }, { count: activeCases }, { count: totalClients },
    { count: todayHearings }, { data: invoices }, { data: upcoming }, { data: recent },
  ] = await Promise.all([
    supabase.from('cases').select('*', { count: 'exact', head: true }).eq('chamber_id', cid),
    supabase.from('cases').select('*', { count: 'exact', head: true }).eq('chamber_id', cid).eq('status', 'active'),
    supabase.from('clients').select('*', { count: 'exact', head: true }).eq('chamber_id', cid),
    supabase.from('hearings').select('*', { count: 'exact', head: true }).eq('chamber_id', cid).eq('date', today),
    supabase.from('invoices').select('amount, paid, status').eq('chamber_id', cid),
    supabase.from('hearings').select('*, cases(title, case_number)').eq('chamber_id', cid).gte('date', today).eq('status', 'Scheduled').order('date').limit(5),
    supabase.from('cases').select('*, clients(name)').eq('chamber_id', cid).order('created_at', { ascending: false }).limit(5),
  ]);

  const totalBilled = (invoices||[]).reduce((a, i) => a + parseFloat(i.amount||0), 0);
  const totalPaid   = (invoices||[]).reduce((a, i) => a + parseFloat(i.paid||0), 0);

  res.json({
    success: true,
    data: {
      stats: { totalCases: totalCases||0, activeCases: activeCases||0, totalClients: totalClients||0, todayHearings: todayHearings||0, totalBilled, totalPaid, totalDue: totalBilled - totalPaid },
      upcomingHearings: upcoming||[],
      recentCases: recent||[],
    },
  });
});

// ── LEGAL RESEARCH ────────────────────────────────────────────────────────────
const LAW_DB = [
  { id: 1, act: 'Penal Code 1860', section: '302', title: 'Punishment for Murder', text: 'Whoever commits murder shall be punished with death, or imprisonment for life, and shall also be liable to fine.' },
  { id: 2, act: 'Penal Code 1860', section: '420', title: 'Cheating', text: 'Whoever cheats and thereby dishonestly induces the person deceived to deliver any property shall be punished with imprisonment up to 7 years and fine.' },
  { id: 3, act: 'Code of Criminal Procedure 1898', section: '496', title: 'Bail in Bailable Offence', text: 'When any person accused of a bailable offence is arrested, they shall be released on bail at any time while in custody.' },
  { id: 4, act: 'Code of Criminal Procedure 1898', section: '497', title: 'Bail in Non-Bailable Offence', text: 'When any person accused of a non-bailable offence is arrested, bail may be granted at the discretion of the court.' },
  { id: 5, act: 'Contract Act 1872', section: '2(h)', title: 'Definition of Contract', text: 'An agreement enforceable by law is a contract.' },
  { id: 6, act: 'Contract Act 1872', section: '73', title: 'Compensation for Breach', text: 'When a contract is broken, the suffering party is entitled to compensation for loss naturally arising from the breach.' },
  { id: 7, act: 'Evidence Act 1872', section: '101', title: 'Burden of Proof', text: 'Whoever desires a court to give judgment as to any legal right must prove the facts they assert.' },
  { id: 8, act: 'Evidence Act 1872', section: '3', title: 'Evidence Defined', text: 'Evidence means all statements the court permits witnesses to make, and all documents produced for inspection of the court.' },
  { id: 9, act: 'Transfer of Property Act 1882', section: '54', title: 'Sale Defined', text: 'Sale is a transfer of ownership in exchange for a price paid or promised.' },
  { id: 10, act: 'Family Courts Ordinance 1985', section: '5', title: 'Jurisdiction', text: 'Family courts have exclusive jurisdiction over dissolution of marriage, dower, maintenance, restitution of conjugal rights, and guardianship.' },
  { id: 11, act: 'Muslim Family Laws Ordinance 1961', section: '7', title: 'Talaq', text: 'A man who divorces his wife must notify the Chairman and the wife in writing. Divorce takes effect 90 days after notice.' },
  { id: 12, act: 'Civil Procedure Code 1908', section: '9', title: 'Civil Courts Jurisdiction', text: 'Courts shall have jurisdiction to try all suits of a civil nature except those expressly barred.' },
];

app.get('/api/research', protect, (req, res) => {
  const { q, act } = req.query;
  let results = [...LAW_DB];
  if (q) { const ql = q.toLowerCase(); results = results.filter(r => r.section.includes(q) || r.title.toLowerCase().includes(ql) || r.text.toLowerCase().includes(ql) || r.act.toLowerCase().includes(ql)); }
  if (act) results = results.filter(r => r.act.toLowerCase().includes(act.toLowerCase()));
  res.json({ success: true, count: results.length, data: results });
});

// ── AI ASSISTANT ──────────────────────────────────────────────────────────────
const AI_KB = {
  bail: 'Under Bangladesh CrPC: Bailable offences — bail is a right (§496). Non-bailable offences — bail is discretionary (§497). Factors: severity, flight risk, prior record, evidence tampering risk. Anticipatory bail available under §498.',
  murder: 'Murder (§300 Penal Code): Punishment under §302 is death or life imprisonment + fine. Culpable homicide (§299/304): up to life imprisonment.',
  contract: 'Contract Act 1872: Valid contract requires offer, acceptance, lawful consideration, capacity, free consent, lawful object. Breach: damages (§73), specific performance, injunction.',
  divorce: 'Muslim divorce (Muslim Family Laws Ordinance 1961): Talaq must be registered, 90-day notice required. Mehr must be paid. Women may seek Khula or judicial divorce under Dissolution of Muslim Marriages Act 1939.',
  land: 'Land disputes: Transfer of Property Act 1882, Registration Act 1908, State Acquisition and Tenancy Act 1950. Ownership through registered deeds. CS/SA/RS/BS records trace ownership.',
  writ: 'Writ jurisdiction: Article 102 Constitution. Types: Certiorari (quash), Mandamus (compel), Prohibition (prevent), Habeas Corpus (detention), Quo Warranto (authority). Filed in High Court Division.',
  evidence: 'Evidence Act 1872: §101 burden of proof, §3 definition, §118 witness competency. Digital evidence: ICT Act 2006, Digital Security Act 2018.',
};

app.post('/api/ai/query', protect, (req, res) => {
  const { question } = req.body;
  if (!question) return res.status(400).json({ success: false, error: 'Question is required.' });
  const q = question.toLowerCase();
  let answer = `For your question about "${question}": Please consult the relevant Bangladesh statute. Primary sources: Constitution 1972, Penal Code 1860, CrPC 1898, Evidence Act 1872, Contract Act 1872.\n\n*AI guidance only — verify with qualified legal counsel.*`;
  for (const [key, val] of Object.entries(AI_KB)) {
    if (q.includes(key)) { answer = val; break; }
  }
  res.json({ success: true, data: { question, answer, timestamp: new Date() } });
});

// ── CAUSE LIST ────────────────────────────────────────────────────────────────
app.get('/api/causelist', protect, async (req, res) => {
  const { court, date } = req.query;
  const targetDate = date || new Date().toISOString().split('T')[0];
  const { data, error } = await supabase.from('hearings')
    .select('*, cases(title, case_number, clients(name))')
    .eq('chamber_id', req.user.chamber_id).eq('date', targetDate)
    .order('time');
  if (error) return res.status(400).json({ success: false, error: error.message });
  const filtered = court ? data.filter(h => h.court?.toLowerCase().includes(court.toLowerCase())) : data;
  res.json({ success: true, court: court||'All Courts', date: targetDate, count: filtered.length, data: filtered });
});

// ── SUBSCRIPTION PAYMENT HISTORY ─────────────────────────────────────────────
app.get('/api/chambers/:id/payments', protect, authorize('admin'), async (req, res) => {
  const { data, error } = await supabase.from('subscription_payments')
    .select('*').eq('chamber_id', req.params.id).order('created_at', { ascending: false });
  if (error) return res.status(400).json({ success: false, error: error.message });
  res.json({ success: true, count: data.length, data });
});

// ─── ERROR HANDLERS ───────────────────────────────────────────────────────────
app.use((req, res) => res.status(404).json({ success: false, error: `Route ${req.method} ${req.originalUrl} not found.` }));
app.use((err, req, res, next) => {
  console.error('❌ Server error:', err.stack);
  res.status(err.status||500).json({ success: false, error: err.message || 'Internal Server Error' });
});

// ─── START ────────────────────────────────────────────────────────────────────
if (process.env.NODE_ENV !== 'test') {
  app.listen(PORT, () => {
    console.log(`\n⚖  LawBox API Server`);
    console.log(`━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━`);
    console.log(`🟢  Running:  http://localhost:${PORT}`);
    console.log(`📋  Health:   http://localhost:${PORT}/api/health`);
    console.log(`🗄  Database: Supabase (PostgreSQL)`);
    console.log(`━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`);
  });
}

module.exports = app;
