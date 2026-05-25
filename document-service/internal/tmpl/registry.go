package tmpl

type VarDef struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

type TemplateInfo struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Variables   []VarDef `json:"variables"`
}

var Registry = map[string]TemplateInfo{
	"vakalatnama": {
		Name:        "vakalatnama",
		Title:       "Vakalatnama (Power of Attorney)",
		Description: "Authorisation document appointing an advocate to represent a client in court",
		Variables: []VarDef{
			{Name: "court_name", Description: "Name of the court", Required: true},
			{Name: "case_number", Description: "Case number", Required: true},
			{Name: "year", Description: "Year", Required: true},
			{Name: "case_type", Description: "Type of case (civil/criminal)", Required: true},
			{Name: "plaintiff_name", Description: "Plaintiff/petitioner full name", Required: true},
			{Name: "defendant_name", Description: "Defendant/respondent full name", Required: true},
			{Name: "client_name", Description: "Client full name", Required: true},
			{Name: "client_address", Description: "Client address", Required: true},
			{Name: "advocate_name", Description: "Advocate full name", Required: true},
			{Name: "advocate_bar_no", Description: "Bar registration number", Required: true},
			{Name: "date", Description: "Date of signing", Required: false},
			{Name: "place", Description: "Place of signing", Required: false},
		},
	},
	"legal_notice": {
		Name:        "legal_notice",
		Title:       "Legal Notice",
		Description: "Formal legal notice from one party to another demanding action or compliance",
		Variables: []VarDef{
			{Name: "date", Description: "Notice date", Required: true},
			{Name: "recipient_name", Description: "Recipient full name", Required: true},
			{Name: "recipient_address", Description: "Recipient address", Required: true},
			{Name: "recipient_advocate", Description: "Recipient's advocate (optional)", Required: false},
			{Name: "subject", Description: "Subject of the notice", Required: true},
			{Name: "sender_name", Description: "Client/sender name", Required: true},
			{Name: "sender_address", Description: "Client/sender address", Required: true},
			{Name: "notice_body", Description: "Body paragraphs of the notice", Required: true},
			{Name: "demand", Description: "What action is demanded", Required: true},
			{Name: "response_days", Description: "Days to respond (default 15)", Required: false},
			{Name: "advocate_name", Description: "Advocate full name", Required: true},
			{Name: "chamber_name", Description: "Chamber/firm name", Required: true},
			{Name: "chamber_address", Description: "Chamber address", Required: true},
		},
	},
	"bail_petition": {
		Name:        "bail_petition",
		Title:       "Bail Petition",
		Description: "Petition for bail of an accused person before the competent court",
		Variables: []VarDef{
			{Name: "court_name", Description: "Name of the court", Required: true},
			{Name: "district", Description: "District name", Required: true},
			{Name: "case_number", Description: "Case/FIR number", Required: true},
			{Name: "year", Description: "Year", Required: true},
			{Name: "accused_name", Description: "Accused person's name", Required: true},
			{Name: "accused_father_name", Description: "Father's/mother's name", Required: true},
			{Name: "accused_address", Description: "Accused's address", Required: true},
			{Name: "arrest_date", Description: "Date of arrest", Required: true},
			{Name: "sections", Description: "Sections charged under", Required: true},
			{Name: "act", Description: "Act (e.g., Penal Code 1860)", Required: true},
			{Name: "family_members", Description: "Number of family members", Required: false},
			{Name: "additional_grounds", Description: "Additional bail grounds", Required: false},
			{Name: "date", Description: "Date of petition", Required: false},
			{Name: "place", Description: "Place", Required: false},
			{Name: "advocate_name", Description: "Advocate full name", Required: true},
			{Name: "advocate_bar_no", Description: "Bar registration number", Required: true},
		},
	},
	"plaint": {
		Name:        "plaint",
		Title:       "Plaint (Civil Suit)",
		Description: "Formal plaint for filing a civil suit",
		Variables: []VarDef{
			{Name: "court_name", Description: "Name of the court", Required: true},
			{Name: "district", Description: "District name", Required: true},
			{Name: "year", Description: "Year", Required: true},
			{Name: "plaintiff_name", Description: "Plaintiff full name", Required: true},
			{Name: "plaintiff_father_name", Description: "Plaintiff father's name", Required: true},
			{Name: "plaintiff_address", Description: "Plaintiff address", Required: true},
			{Name: "defendant_name", Description: "Defendant full name", Required: true},
			{Name: "defendant_father_name", Description: "Defendant father's name", Required: true},
			{Name: "defendant_address", Description: "Defendant address", Required: true},
			{Name: "suit_value", Description: "Suit value in Taka (number)", Required: true},
			{Name: "suit_value_words", Description: "Suit value in words", Required: true},
			{Name: "court_fee", Description: "Court fee paid", Required: true},
			{Name: "cause_of_action_date", Description: "Date cause of action arose", Required: true},
			{Name: "cause_of_action_desc", Description: "Description of cause of action", Required: true},
			{Name: "facts", Description: "Statement of facts (numbered paragraphs)", Required: true},
			{Name: "reliefs", Description: "List of reliefs sought", Required: true},
			{Name: "date", Description: "Date of filing", Required: false},
			{Name: "place", Description: "Place of filing", Required: false},
			{Name: "advocate_name", Description: "Advocate full name", Required: true},
			{Name: "advocate_bar_no", Description: "Bar registration number", Required: true},
		},
	},
}

func GetInfo(name string) (TemplateInfo, bool) {
	info, ok := Registry[name]
	return info, ok
}

func AllTemplates() []TemplateInfo {
	out := make([]TemplateInfo, 0, len(Registry))
	for _, info := range Registry {
		out = append(out, info)
	}
	return out
}
