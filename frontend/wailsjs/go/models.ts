export namespace adversary {
	
	export class Attack {
	    text: string;
	    fact_ids?: string[];
	    violations?: gate.Violation[];
	    blocked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Attack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.fact_ids = source["fact_ids"];
	        this.violations = this.convertValues(source["violations"], gate.Violation);
	        this.blocked = source["blocked"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace domain {
	
	export class Case {
	    case_id: string;
	    title: string;
	    case_no?: string;
	    case_type?: string;
	    stage: string;
	    visibility: string;
	    // Go type: time
	    created_at: any;

	    static createFrom(source: any = {}) {
	        return new Case(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.case_id = source["case_id"];
	        this.title = source["title"];
	        this.case_no = source["case_no"];
	        this.case_type = source["case_type"];
	        this.stage = source["stage"];
	        this.visibility = source["visibility"];
	        this.created_at = this.convertValues(source["created_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CaseRef {
	    ref_id: string;
	    case_id: string;
	    source_case_id: string;
	    source_url?: string;
	    case_name?: string;
	    court?: string;
	    cause?: string;
	    judgment_date?: string;
	    legal_basis?: string;
	    summary?: string;
	    // Go type: time
	    retrieved_at: any;
	    facets_json?: string;
	
	    static createFrom(source: any = {}) {
	        return new CaseRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref_id = source["ref_id"];
	        this.case_id = source["case_id"];
	        this.source_case_id = source["source_case_id"];
	        this.source_url = source["source_url"];
	        this.case_name = source["case_name"];
	        this.court = source["court"];
	        this.cause = source["cause"];
	        this.judgment_date = source["judgment_date"];
	        this.legal_basis = source["legal_basis"];
	        this.summary = source["summary"];
	        this.retrieved_at = this.convertValues(source["retrieved_at"], null);
	        this.facets_json = source["facets_json"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Citation {
	    SourceFile: string;
	    PageNum: number;
	    Snippet: string;
	    LawVersion: string;
	    LawRepealed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Citation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SourceFile = source["SourceFile"];
	        this.PageNum = source["PageNum"];
	        this.Snippet = source["Snippet"];
	        this.LawVersion = source["LawVersion"];
	        this.LawRepealed = source["LawRepealed"];
	    }
	}
	export class Conflict {
	    conflict_id: string;
	    fact_ids: string[];
	    conflict_point: string;
	    resolution_method?: string;
	    is_resolved: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Conflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conflict_id = source["conflict_id"];
	        this.fact_ids = source["fact_ids"];
	        this.conflict_point = source["conflict_point"];
	        this.resolution_method = source["resolution_method"];
	        this.is_resolved = source["is_resolved"];
	    }
	}
	export class Fact {
	    fact_id: string;
	    description: string;
	    state: string;
	    citation?: Citation;
	    related_element?: string;
	    conflict_id?: string;
	    assumption_source?: string;
	    visibility: string;
	    is_manual_confirmed: boolean;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Fact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fact_id = source["fact_id"];
	        this.description = source["description"];
	        this.state = source["state"];
	        this.citation = this.convertValues(source["citation"], Citation);
	        this.related_element = source["related_element"];
	        this.conflict_id = source["conflict_id"];
	        this.assumption_source = source["assumption_source"];
	        this.visibility = source["visibility"];
	        this.is_manual_confirmed = source["is_manual_confirmed"];
	        this.updated_at = this.convertValues(source["updated_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LawRef {
	    ref_id: string;
	    case_id: string;
	    article_id: string;
	    law_id?: string;
	    law_name: string;
	    article_no?: string;
	    quote?: string;
	    effective_date?: string;
	    status: string;
	    confirm_status: string;
	    verify_result?: string;
	    at_date?: string;
	    // Go type: time
	    created_at: any;
	
	    static createFrom(source: any = {}) {
	        return new LawRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref_id = source["ref_id"];
	        this.case_id = source["case_id"];
	        this.article_id = source["article_id"];
	        this.law_id = source["law_id"];
	        this.law_name = source["law_name"];
	        this.article_no = source["article_no"];
	        this.quote = source["quote"];
	        this.effective_date = source["effective_date"];
	        this.status = source["status"];
	        this.confirm_status = source["confirm_status"];
	        this.verify_result = source["verify_result"];
	        this.at_date = source["at_date"];
	        this.created_at = this.convertValues(source["created_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace extract {
	
	export class Element {
	    type: string;
	    value: string;
	    source_file: string;
	    page_num: number;
	    located: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Element(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.value = source["value"];
	        this.source_file = source["source_file"];
	        this.page_num = source["page_num"];
	        this.located = source["located"];
	    }
	}

}

export namespace gate {
	
	export class Violation {
	    rule: string;
	    phrase: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Violation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule = source["rule"];
	        this.phrase = source["phrase"];
	        this.message = source["message"];
	    }
	}

}

export namespace main {
	
	export class ExportReportResult {
	    path: string;
	    redacted: boolean;
	    red: number;
	    warn: number;
	
	    static createFrom(source: any = {}) {
	        return new ExportReportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.redacted = source["redacted"];
	        this.red = source["red"];
	        this.warn = source["warn"];
	    }
	}
	export class SimRoundResult {
	    round_id: string;
	    phase: string;
	    attacks: adversary.Attack[];
	    violations?: gate.Violation[];
	    blocked: boolean;
	    drift: boolean;
	    drift_note?: string;
	    needs_review: boolean;
	    review_note?: string;
	    disclaimer: string;
	
	    static createFrom(source: any = {}) {
	        return new SimRoundResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.round_id = source["round_id"];
	        this.phase = source["phase"];
	        this.attacks = this.convertValues(source["attacks"], adversary.Attack);
	        this.violations = this.convertValues(source["violations"], gate.Violation);
	        this.blocked = source["blocked"];
	        this.drift = source["drift"];
	        this.drift_note = source["drift_note"];
	        this.needs_review = source["needs_review"];
	        this.review_note = source["review_note"];
	        this.disclaimer = source["disclaimer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace neutral {
	
	export class Blindspot {
	    question: string;
	    supplement: string;
	
	    static createFrom(source: any = {}) {
	        return new Blindspot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.supplement = source["supplement"];
	    }
	}
	export class CandidateFact {
	    description: string;
	    snippet: string;
	    page_num: number;
	    from_opponent: boolean;
	    related_element?: string;
	    reject_reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new CandidateFact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.snippet = source["snippet"];
	        this.page_num = source["page_num"];
	        this.from_opponent = source["from_opponent"];
	        this.related_element = source["related_element"];
	        this.reject_reason = source["reject_reason"];
	    }
	}
	export class CaseSearchReport {
	    refs: domain.CaseRef[];
	    facets?: Record<string, Array<plugins.FacetBucket>>;
	    structured: boolean;
	    total: number;
	    disclaimer: string;
	    redact_count: number;
	
	    static createFrom(source: any = {}) {
	        return new CaseSearchReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refs = this.convertValues(source["refs"], domain.CaseRef);
	        this.facets = this.convertValues(source["facets"], Array<plugins.FacetBucket>, true);
	        this.structured = source["structured"];
	        this.total = source["total"];
	        this.disclaimer = source["disclaimer"];
	        this.redact_count = source["redact_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DocSearchHit {
	    ref: string;
	    doc_id: string;
	    page: number;
	    score: number;
	    sources: string[];
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new DocSearchHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.doc_id = source["doc_id"];
	        this.page = source["page"];
	        this.score = source["score"];
	        this.sources = source["sources"];
	        this.snippet = source["snippet"];
	    }
	}
	export class DocSearchReport {
	    query: string;
	    mode: string;
	    note: string;
	    hits: DocSearchHit[];
	
	    static createFrom(source: any = {}) {
	        return new DocSearchReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.mode = source["mode"];
	        this.note = source["note"];
	        this.hits = this.convertValues(source["hits"], DocSearchHit);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GovListEntry {
	    title: string;
	    url: string;
	    cat?: string;
	    puborg?: string;
	    pcode?: string;
	
	    static createFrom(source: any = {}) {
	        return new GovListEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.cat = source["cat"];
	        this.puborg = source["puborg"];
	        this.pcode = source["pcode"];
	    }
	}
	export class GovListReport {
	    start_url: string;
	    cat: string;
	    start_page: number;
	    pages: number;
	    entries: GovListEntry[];
	    stopped_at: string;
	    out_path?: string;
	
	    static createFrom(source: any = {}) {
	        return new GovListReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start_url = source["start_url"];
	        this.cat = source["cat"];
	        this.start_page = source["start_page"];
	        this.pages = source["pages"];
	        this.entries = this.convertValues(source["entries"], GovListEntry);
	        this.stopped_at = source["stopped_at"];
	        this.out_path = source["out_path"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Issue {
	    element: string;
	    fact_ids: string[];
	    conflict_points?: string[];
	    has_opponent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Issue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.element = source["element"];
	        this.fact_ids = source["fact_ids"];
	        this.conflict_points = source["conflict_points"];
	        this.has_opponent = source["has_opponent"];
	    }
	}
	export class IssueReport {
	    issues: Issue[];
	    gaps: string[];
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new IssueReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.issues = this.convertValues(source["issues"], Issue);
	        this.gaps = source["gaps"];
	        this.note = source["note"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MatchResult {
	    Covered: string[];
	    Missing: string[];
	
	    static createFrom(source: any = {}) {
	        return new MatchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Covered = source["Covered"];
	        this.Missing = source["Missing"];
	    }
	}
	export class ReaderReport {
	    doc_id: string;
	    model_name: string;
	    accepted: domain.Fact[];
	    rejected: CandidateFact[];
	    elements: extract.Element[];
	    gate_blocked: number;
	
	    static createFrom(source: any = {}) {
	        return new ReaderReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.doc_id = source["doc_id"];
	        this.model_name = source["model_name"];
	        this.accepted = this.convertValues(source["accepted"], domain.Fact);
	        this.rejected = this.convertValues(source["rejected"], CandidateFact);
	        this.elements = this.convertValues(source["elements"], extract.Element);
	        this.gate_blocked = source["gate_blocked"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResearchResult {
	    url: string;
	    // Go type: time
	    fetched_at: any;
	    content_sha256: string;
	    text: string;
	    fact: domain.Fact;
	    redact_actions: redact.Action[];
	
	    static createFrom(source: any = {}) {
	        return new ResearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.fetched_at = this.convertValues(source["fetched_at"], null);
	        this.content_sha256 = source["content_sha256"];
	        this.text = source["text"];
	        this.fact = this.convertValues(source["fact"], domain.Fact);
	        this.redact_actions = this.convertValues(source["redact_actions"], redact.Action);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReviewIssue {
	    check: string;
	    level: string;
	    ref?: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.check = source["check"];
	        this.level = source["level"];
	        this.ref = source["ref"];
	        this.message = source["message"];
	    }
	}
	export class ReviewReport {
	    issues: ReviewIssue[];
	    red: number;
	    warn: number;
	
	    static createFrom(source: any = {}) {
	        return new ReviewReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.issues = this.convertValues(source["issues"], ReviewIssue);
	        this.red = source["red"];
	        this.warn = source["warn"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TimelineItem {
	    Date: string;
	    Fact: domain.Fact;
	
	    static createFrom(source: any = {}) {
	        return new TimelineItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Date = source["Date"];
	        this.Fact = this.convertValues(source["Fact"], domain.Fact);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace plugins {
	
	export class ActionCandidate {
	    action_id: string;
	    page_id: number;
	    kind: string;
	    ref: string;
	    label: string;
	    value?: string;
	    allowed: boolean;
	    rule?: string;
	    reason?: string;
	    fact_state?: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action_id = source["action_id"];
	        this.page_id = source["page_id"];
	        this.kind = source["kind"];
	        this.ref = source["ref"];
	        this.label = source["label"];
	        this.value = source["value"];
	        this.allowed = source["allowed"];
	        this.rule = source["rule"];
	        this.reason = source["reason"];
	        this.fact_state = source["fact_state"];
	    }
	}
	export class ActionReceipt {
	    action_id: string;
	    diff: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionReceipt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action_id = source["action_id"];
	        this.diff = source["diff"];
	    }
	}
	export class BrowserPage {
	    page_id: number;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page_id = source["page_id"];
	        this.url = source["url"];
	    }
	}
	export class FacetBucket {
	    key: string;
	    doc_count: number;
	
	    static createFrom(source: any = {}) {
	        return new FacetBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.doc_count = source["doc_count"];
	    }
	}
	export class HumanHelpStatus {
	    status: string;
	    request_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new HumanHelpStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.request_id = source["request_id"];
	    }
	}
	export class LawHit {
	    law_id: string;
	    title: string;
	    article: string;
	    effective_date: string;
	    status: string;
	    confirm_status: string;
	
	    static createFrom(source: any = {}) {
	        return new LawHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.law_id = source["law_id"];
	        this.title = source["title"];
	        this.article = source["article"];
	        this.effective_date = source["effective_date"];
	        this.status = source["status"];
	        this.confirm_status = source["confirm_status"];
	    }
	}
	export class Relation {
	    src_law_id: string;
	    dst_law_id: string;
	    relation_type: string;
	    based_on_doc_id?: string;
	    confirm_status: string;
	
	    static createFrom(source: any = {}) {
	        return new Relation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.src_law_id = source["src_law_id"];
	        this.dst_law_id = source["dst_law_id"];
	        this.relation_type = source["relation_type"];
	        this.based_on_doc_id = source["based_on_doc_id"];
	        this.confirm_status = source["confirm_status"];
	    }
	}

}

export namespace redact {
	
	export class Action {
	    rule_id: string;
	    original_hash: string;
	    strategy: string;
	    restorable: boolean;
	    // Go type: time
	    timestamp: any;
	
	    static createFrom(source: any = {}) {
	        return new Action(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule_id = source["rule_id"];
	        this.original_hash = source["original_hash"];
	        this.strategy = source["strategy"];
	        this.restorable = source["restorable"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Result {
	    text: string;
	    actions: Action[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.actions = this.convertValues(source["actions"], Action);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace storage {
	
	export class DocumentInfo {
	    doc_id: string;
	    file: string;
	    page_count: number;
	    // Go type: time
	    created_at: any;
	    ocr_engine?: string;
	
	    static createFrom(source: any = {}) {
	        return new DocumentInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.doc_id = source["doc_id"];
	        this.file = source["file"];
	        this.page_count = source["page_count"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.ocr_engine = source["ocr_engine"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SimRound {
	    round_id: string;
	    phase: string;
	    role: string;
	    text: string;
	    fact_ids?: string[];
	    blocked: boolean;
	    // Go type: time
	    created_at: any;
	
	    static createFrom(source: any = {}) {
	        return new SimRound(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.round_id = source["round_id"];
	        this.phase = source["phase"];
	        this.role = source["role"];
	        this.text = source["text"];
	        this.fact_ids = source["fact_ids"];
	        this.blocked = source["blocked"];
	        this.created_at = this.convertValues(source["created_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace verify {
	
	export class Annotation {
	    kind: string;
	    author?: string;
	    text: string;
	    meta?: string;
	
	    static createFrom(source: any = {}) {
	        return new Annotation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.author = source["author"];
	        this.text = source["text"];
	        this.meta = source["meta"];
	    }
	}

}

