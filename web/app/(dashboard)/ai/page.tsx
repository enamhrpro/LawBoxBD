'use client';

import { useEffect, useState, useRef, useCallback } from 'react';
import { Bot, Send, Plus, Trash2, MessageSquare, Database, Sparkles } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { ai as aiApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import type { AIConversation, AIConversationDetail, AIMessage, AILanguage } from '@/types';

type Provider = 'auto' | 'openai' | 'gemini' | 'claude';

const PROVIDER_LABELS: Record<Provider, string> = {
  auto: 'Auto',
  openai: 'GPT-4o',
  gemini: 'Gemini',
  claude: 'Claude',
};

const PROVIDER_COLORS: Record<Provider, string> = {
  auto: 'bg-slate-100 text-slate-700',
  openai: 'bg-green-50 text-green-700',
  gemini: 'bg-blue-50 text-blue-700',
  claude: 'bg-orange-50 text-orange-700',
};

function ProviderBadge({ provider }: { provider?: string }) {
  if (!provider || provider === 'auto') return null;
  const key = provider as Provider;
  return (
    <span className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ${PROVIDER_COLORS[key] ?? 'bg-slate-100 text-slate-600'}`}>
      <Sparkles className="h-2.5 w-2.5" />
      {PROVIDER_LABELS[key] ?? provider}
    </span>
  );
}

function MessageBubble({ msg, ragEnabled }: { msg: AIMessage; ragEnabled: boolean }) {
  const isUser = msg.role === 'user';
  return (
    <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} mb-4`}>
      {!isUser && (
        <div className="flex-shrink-0 h-7 w-7 rounded-full bg-brand-navy flex items-center justify-center mr-2 mt-0.5">
          <Bot className="h-4 w-4 text-white" />
        </div>
      )}
      <div className={`max-w-[75%] ${isUser ? '' : 'space-y-1.5'}`}>
        <div
          className={`rounded-2xl px-4 py-2.5 text-sm whitespace-pre-wrap leading-relaxed ${
            isUser
              ? 'bg-brand-navy text-white rounded-tr-sm'
              : 'bg-slate-100 text-slate-800 rounded-tl-sm'
          }`}
        >
          {msg.content}
        </div>
        {!isUser && (
          <div className="flex items-center gap-1.5 px-1">
            {ragEnabled && (
              <span className="inline-flex items-center gap-1 text-xs text-slate-400">
                <Database className="h-2.5 w-2.5" /> RAG
              </span>
            )}
            <span className="text-xs text-slate-300">{formatDate(msg.created_at)}</span>
          </div>
        )}
      </div>
    </div>
  );
}

export default function AIPage() {
  const [conversations, setConversations] = useState<AIConversation[]>([]);
  const [activeId, setActiveId] = useState<string | null>(null);
  const [messages, setMessages] = useState<AIMessage[]>([]);
  const [question, setQuestion] = useState('');
  const [sending, setSending] = useState(false);
  const [loadingConv, setLoadingConv] = useState(false);
  const [language, setLanguage] = useState<AILanguage>('en');
  const [provider, setProvider] = useState<Provider>('auto');
  const [ragEnabled, setRagEnabled] = useState(false);
  const [error, setError] = useState('');
  const bottomRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const loadConversations = useCallback(async () => {
    try {
      const res = await aiApi.listConversations({ limit: 50 });
      setConversations(res.data ?? []);
    } catch {
      setConversations([]);
    }
  }, []);

  useEffect(() => { loadConversations(); }, [loadConversations]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  async function openConversation(id: string) {
    setLoadingConv(true);
    setActiveId(id);
    setError('');
    try {
      const detail: AIConversationDetail = await aiApi.getConversation(id);
      setMessages(detail.messages ?? []);
    } catch {
      setMessages([]);
    } finally {
      setLoadingConv(false);
    }
  }

  function newConversation() {
    setActiveId(null);
    setMessages([]);
    setError('');
    textareaRef.current?.focus();
  }

  async function handleDelete(id: string, e: React.MouseEvent) {
    e.stopPropagation();
    if (!confirm('Delete this conversation?')) return;
    await aiApi.deleteConversation(id);
    if (activeId === id) newConversation();
    loadConversations();
  }

  async function handleSend(e?: React.FormEvent) {
    e?.preventDefault();
    const q = question.trim();
    if (!q || sending) return;

    const optimistic: AIMessage = {
      id: crypto.randomUUID(),
      conversation_id: activeId ?? '',
      role: 'user',
      content: q,
      language,
      tokens: 0,
      created_at: new Date().toISOString(),
    };
    setMessages((prev) => [...prev, optimistic]);
    setQuestion('');
    setSending(true);
    setError('');

    try {
      const res = await aiApi.ask(
        q,
        activeId ?? undefined,
        language,
        provider === 'auto' ? undefined : provider,
        ragEnabled,
      );
      if (!activeId) {
        setActiveId(res.conversation_id);
        loadConversations();
      }
      setMessages((prev) => [...prev, res.message]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Request failed');
      setMessages((prev) => prev.filter((m) => m.id !== optimistic.id));
    } finally {
      setSending(false);
      textareaRef.current?.focus();
    }
  }

  function handleKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  }

  return (
    <>
      <Header title="AI Assistant" />

      <div className="flex-1 flex overflow-hidden">
        {/* Sidebar — conversation history */}
        <aside className="w-56 flex-shrink-0 border-r border-slate-100 bg-slate-50 flex flex-col">
          <div className="p-3 border-b border-slate-100">
            <Button size="sm" className="w-full" onClick={newConversation}>
              <Plus className="h-3.5 w-3.5" />
              New chat
            </Button>
          </div>
          <div className="flex-1 overflow-y-auto py-2 space-y-0.5 px-2">
            {conversations.length === 0 ? (
              <p className="text-xs text-slate-400 text-center mt-6">No conversations yet</p>
            ) : (
              conversations.map((c) => (
                <button
                  key={c.id}
                  onClick={() => openConversation(c.id)}
                  className={`w-full text-left rounded-lg px-3 py-2 text-xs group flex items-start gap-2 transition-colors ${
                    activeId === c.id
                      ? 'bg-brand-navy text-white'
                      : 'text-slate-600 hover:bg-slate-200'
                  }`}
                >
                  <MessageSquare className="h-3.5 w-3.5 flex-shrink-0 mt-0.5" />
                  <span className="flex-1 truncate">{c.title}</span>
                  <Trash2
                    className={`h-3 w-3 flex-shrink-0 opacity-0 group-hover:opacity-100 transition-opacity ${
                      activeId === c.id ? 'text-white/70 hover:text-white' : 'text-slate-400 hover:text-red-500'
                    }`}
                    onClick={(e) => handleDelete(c.id, e)}
                  />
                </button>
              ))
            )}
          </div>
        </aside>

        {/* Main chat area */}
        <div className="flex-1 flex flex-col min-h-0">
          {/* Model controls bar */}
          <div className="flex items-center gap-2 px-4 py-2 border-b border-slate-100 bg-slate-50/50 flex-wrap">
            <span className="text-xs font-medium text-slate-500">Model:</span>
            <div className="flex rounded-lg border border-slate-200 p-0.5 gap-0.5">
              {(Object.keys(PROVIDER_LABELS) as Provider[]).map((p) => (
                <button
                  key={p}
                  onClick={() => setProvider(p)}
                  className={`px-2.5 py-1 rounded text-xs font-medium transition-colors ${provider === p ? 'bg-brand-navy text-white' : 'text-slate-500 hover:text-slate-700'}`}
                >
                  {PROVIDER_LABELS[p]}
                </button>
              ))}
            </div>
            <button
              onClick={() => setRagEnabled((v) => !v)}
              className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors ${
                ragEnabled ? 'border-blue-300 bg-blue-50 text-blue-700' : 'border-slate-200 text-slate-500 hover:text-slate-700'
              }`}
            >
              <Database className="h-3 w-3" />
              RAG {ragEnabled ? 'ON' : 'OFF'}
            </button>
            <div className="ml-auto">
              <select
                value={language}
                onChange={(e) => setLanguage(e.target.value as AILanguage)}
                className="rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs text-slate-600 focus:outline-none focus:ring-2 focus:ring-brand-navy"
              >
                <option value="en">English</option>
                <option value="bn">বাংলা</option>
              </select>
            </div>
          </div>

          {/* Messages */}
          <div className="flex-1 overflow-y-auto p-4 lg:p-6">
            {loadingConv ? (
              <div className="flex justify-center mt-12">
                <div className="h-6 w-6 rounded-full border-2 border-brand-navy border-t-transparent animate-spin" />
              </div>
            ) : messages.length === 0 ? (
              <div className="flex flex-col items-center justify-center h-full text-center py-16">
                <div className="h-14 w-14 rounded-2xl bg-brand-navy/10 flex items-center justify-center mb-4">
                  <Bot className="h-8 w-8 text-brand-navy" />
                </div>
                <h2 className="text-lg font-semibold text-slate-800 mb-1">LawBox AI Assistant</h2>
                <p className="text-sm text-slate-500 max-w-sm">
                  Ask questions about Bangladeshi law, draft legal summaries, or analyse your cases.
                  Enable <strong>RAG</strong> to ground answers in your knowledge base.
                </p>
                <div className="mt-4 flex gap-2 flex-wrap justify-center">
                  <ProviderBadge provider={provider} />
                  {ragEnabled && (
                    <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-blue-50 text-blue-700">
                      <Database className="h-2.5 w-2.5" /> Knowledge Base Active
                    </span>
                  )}
                </div>
                <div className="mt-6 flex flex-wrap gap-2 justify-center">
                  {[
                    'What is the procedure for filing a writ petition?',
                    'Explain Section 144 of CrPC',
                    'How is bail granted in a murder case?',
                  ].map((hint) => (
                    <button
                      key={hint}
                      onClick={() => { setQuestion(hint); textareaRef.current?.focus(); }}
                      className="rounded-full border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-600 hover:border-brand-navy hover:text-brand-navy transition-colors"
                    >
                      {hint}
                    </button>
                  ))}
                </div>
              </div>
            ) : (
              <>
                {messages.map((m) => <MessageBubble key={m.id} msg={m} ragEnabled={ragEnabled} />)}
                {sending && (
                  <div className="flex justify-start mb-4">
                    <div className="flex-shrink-0 h-7 w-7 rounded-full bg-brand-navy flex items-center justify-center mr-2 mt-0.5">
                      <Bot className="h-4 w-4 text-white" />
                    </div>
                    <div className="bg-slate-100 rounded-2xl rounded-tl-sm px-4 py-3 flex gap-1 items-center">
                      <span className="h-1.5 w-1.5 rounded-full bg-slate-400 animate-bounce [animation-delay:0ms]" />
                      <span className="h-1.5 w-1.5 rounded-full bg-slate-400 animate-bounce [animation-delay:150ms]" />
                      <span className="h-1.5 w-1.5 rounded-full bg-slate-400 animate-bounce [animation-delay:300ms]" />
                    </div>
                  </div>
                )}
                <div ref={bottomRef} />
              </>
            )}
          </div>

          {/* Error */}
          {error && (
            <div className="mx-4 mb-2 rounded-lg bg-red-50 border border-red-200 px-3 py-2 text-xs text-red-700">
              {error}
            </div>
          )}

          {/* Input */}
          <div className="border-t border-slate-100 p-4">
            <form onSubmit={handleSend} className="flex gap-2 items-end">
              <div className="flex-1 relative">
                <textarea
                  ref={textareaRef}
                  value={question}
                  onChange={(e) => setQuestion(e.target.value)}
                  onKeyDown={handleKeyDown}
                  placeholder="Ask a legal question… (Enter to send, Shift+Enter for newline)"
                  rows={1}
                  className="w-full resize-none rounded-xl border border-slate-200 bg-white px-4 py-3 text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-brand-navy focus:border-transparent max-h-32 overflow-y-auto"
                  style={{ minHeight: '48px' }}
                />
              </div>
              <Button type="submit" disabled={!question.trim() || sending} size="sm" className="h-10 px-3">
                <Send className="h-4 w-4" />
              </Button>
            </form>
          </div>
        </div>
      </div>
    </>
  );
}
