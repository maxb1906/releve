export namespace alerts {
	
	export class Alert {
	    severity: string;
	    category: string;
	    rule: string;
	    title: string;
	    detail?: string;
	    entity_key?: string;
	
	    static createFrom(source: any = {}) {
	        return new Alert(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.severity = source["severity"];
	        this.category = source["category"];
	        this.rule = source["rule"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.entity_key = source["entity_key"];
	    }
	}
	export class Thresholds {
	    cert_critical_days: number;
	    cert_warning_days: number;
	    eol_warning_days: number;
	
	    static createFrom(source: any = {}) {
	        return new Thresholds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cert_critical_days = source["cert_critical_days"];
	        this.cert_warning_days = source["cert_warning_days"];
	        this.eol_warning_days = source["eol_warning_days"];
	    }
	}

}

export namespace diff {
	
	export class FieldDiff {
	    field: string;
	    a: string;
	    b: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.a = source["a"];
	        this.b = source["b"];
	    }
	}
	export class Change {
	    type: string;
	    category: string;
	    kind: string;
	    key: string;
	    name: string;
	    a?: snapshot.Entity;
	    b?: snapshot.Entity;
	    fields?: FieldDiff[];
	    score: number;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new Change(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.category = source["category"];
	        this.kind = source["kind"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.a = this.convertValues(source["a"], snapshot.Entity);
	        this.b = this.convertValues(source["b"], snapshot.Entity);
	        this.fields = this.convertValues(source["fields"], FieldDiff);
	        this.score = source["score"];
	        this.reason = source["reason"];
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
	
	export class Options {
	    IncludeSame: boolean;
	    KeepNoise: boolean;
	    Categories: string[];
	    IgnoreAttrs: string[];
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.IncludeSame = source["IncludeSame"];
	        this.KeepNoise = source["KeepNoise"];
	        this.Categories = source["Categories"];
	        this.IgnoreAttrs = source["IgnoreAttrs"];
	    }
	}
	export class Stats {
	    added: number;
	    removed: number;
	    modified: number;
	    same: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.added = source["added"];
	        this.removed = source["removed"];
	        this.modified = source["modified"];
	        this.same = source["same"];
	    }
	}
	export class Side {
	    name: string;
	    host: snapshot.Host;
	    // Go type: time
	    created_at: any;
	    entities: number;
	    degraded: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Side(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.host = this.convertValues(source["host"], snapshot.Host);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.entities = source["entities"];
	        this.degraded = source["degraded"];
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
	    a: Side;
	    b: Side;
	    changes: Change[];
	    stats: Record<string, Stats>;
	    ignored: number;
	    warnings?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.a = this.convertValues(source["a"], Side);
	        this.b = this.convertValues(source["b"], Side);
	        this.changes = this.convertValues(source["changes"], Change);
	        this.stats = this.convertValues(source["stats"], Stats, true);
	        this.ignored = source["ignored"];
	        this.warnings = source["warnings"];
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

export namespace fleet {
	
	export class CertExpiry {
	    machine: string;
	    name: string;
	    store: string;
	    not_after: string;
	    days_left: number;
	    thumbprint: string;
	
	    static createFrom(source: any = {}) {
	        return new CertExpiry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.machine = source["machine"];
	        this.name = source["name"];
	        this.store = source["store"];
	        this.not_after = source["not_after"];
	        this.days_left = source["days_left"];
	        this.thumbprint = source["thumbprint"];
	    }
	}
	export class Row {
	    id: string;
	    category: string;
	    kind: string;
	    name: string;
	    publisher?: string;
	    arch?: string;
	    versions: string[];
	    present: number;
	    divergent: boolean;
	    latest?: string;
	
	    static createFrom(source: any = {}) {
	        return new Row(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.category = source["category"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.publisher = source["publisher"];
	        this.arch = source["arch"];
	        this.versions = source["versions"];
	        this.present = source["present"];
	        this.divergent = source["divergent"];
	        this.latest = source["latest"];
	    }
	}
	export class Machine {
	    name: string;
	    os: string;
	    arch: string;
	    // Go type: time
	    created_at: any;
	    file?: string;
	    entities: number;
	    alerts: Record<string, number>;
	    degraded: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Machine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.file = source["file"];
	        this.entities = source["entities"];
	        this.alerts = source["alerts"];
	        this.degraded = source["degraded"];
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
	export class Fleet {
	    machines: Machine[];
	    rows: Row[];
	    certs: CertExpiry[];
	    warnings?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Fleet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.machines = this.convertValues(source["machines"], Machine);
	        this.rows = this.convertValues(source["rows"], Row);
	        this.certs = this.convertValues(source["certs"], CertExpiry);
	        this.warnings = source["warnings"];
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

export namespace focus {
	
	export class Candidate {
	    path: string;
	    via: string;
	    version?: string;
	    machine?: string;
	    skipped?: string;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.via = source["via"];
	        this.version = source["version"];
	        this.machine = source["machine"];
	        this.skipped = source["skipped"];
	    }
	}
	export class Env {
	    system_root: string;
	    os_arch: string;
	    known_dlls: Record<string, boolean>;
	    path: string[];
	    safe_dll_search_mode: boolean;
	    max_depth: number;
	
	    static createFrom(source: any = {}) {
	        return new Env(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system_root = source["system_root"];
	        this.os_arch = source["os_arch"];
	        this.known_dlls = source["known_dlls"];
	        this.path = source["path"];
	        this.safe_dll_search_mode = source["safe_dll_search_mode"];
	        this.max_depth = source["max_depth"];
	    }
	}
	export class Node {
	    name: string;
	    resolved?: string;
	    via?: string;
	    status: string;
	    version?: string;
	    company?: string;
	    machine?: string;
	    delay_load?: boolean;
	    note?: string;
	    parent?: string;
	    depth: number;
	    candidates?: Candidate[];
	    children?: Node[];
	
	    static createFrom(source: any = {}) {
	        return new Node(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.resolved = source["resolved"];
	        this.via = source["via"];
	        this.status = source["status"];
	        this.version = source["version"];
	        this.company = source["company"];
	        this.machine = source["machine"];
	        this.delay_load = source["delay_load"];
	        this.note = source["note"];
	        this.parent = source["parent"];
	        this.depth = source["depth"];
	        this.candidates = this.convertValues(source["candidates"], Candidate);
	        this.children = this.convertValues(source["children"], Node);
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
	export class Requirement {
	    kind: string;
	    name: string;
	    version?: string;
	    arch?: string;
	    source: string;
	    status?: string;
	    found?: string;
	
	    static createFrom(source: any = {}) {
	        return new Requirement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.arch = source["arch"];
	        this.source = source["source"];
	        this.status = source["status"];
	        this.found = source["found"];
	    }
	}
	export class Result {
	    exe: string;
	    info?: pefile.Info;
	    manifest: pefile.Manifest;
	    root?: Node;
	    flat: Node[];
	    requirements?: Requirement[];
	    warnings?: string[];
	    env: Env;
	    counts: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exe = source["exe"];
	        this.info = this.convertValues(source["info"], pefile.Info);
	        this.manifest = this.convertValues(source["manifest"], pefile.Manifest);
	        this.root = this.convertValues(source["root"], Node);
	        this.flat = this.convertValues(source["flat"], Node);
	        this.requirements = this.convertValues(source["requirements"], Requirement);
	        this.warnings = source["warnings"];
	        this.env = this.convertValues(source["env"], Env);
	        this.counts = source["counts"];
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

export namespace main {
	
	export class AppInfo {
	    version: string;
	    eol_date: string;
	    platform: string;
	    can_collect: boolean;
	    host: snapshot.Host;
	    collectors: string[];
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.eol_date = source["eol_date"];
	        this.platform = source["platform"];
	        this.can_collect = source["can_collect"];
	        this.host = this.convertValues(source["host"], snapshot.Host);
	        this.collectors = source["collectors"];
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
	export class CollectRequest {
	    label: string;
	    include_keys: boolean;
	    focus_exes: string[];
	    skip: string[];
	
	    static createFrom(source: any = {}) {
	        return new CollectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.include_keys = source["include_keys"];
	        this.focus_exes = source["focus_exes"];
	        this.skip = source["skip"];
	    }
	}
	export class FleetView {
	    fleet?: fleet.Fleet;
	    dir: string;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new FleetView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fleet = this.convertValues(source["fleet"], fleet.Fleet);
	        this.dir = source["dir"];
	        this.warnings = source["warnings"];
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
	export class FocusView {
	    result?: focus.Result;
	    flat: focus.Node[];
	    reqs: focus.Requirement[];
	
	    static createFrom(source: any = {}) {
	        return new FocusView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.result = this.convertValues(source["result"], focus.Result);
	        this.flat = this.convertValues(source["flat"], focus.Node);
	        this.reqs = this.convertValues(source["reqs"], focus.Requirement);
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
	export class Summary {
	    id: string;
	    name: string;
	    path: string;
	    // Go type: time
	    created_at: any;
	    host: snapshot.Host;
	    entities: number;
	    counts: Record<string, number>;
	    alerts: Record<string, number>;
	    degraded: boolean;
	    contains_keys: boolean;
	    has_focus: string[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.host = this.convertValues(source["host"], snapshot.Host);
	        this.entities = source["entities"];
	        this.counts = source["counts"];
	        this.alerts = source["alerts"];
	        this.degraded = source["degraded"];
	        this.contains_keys = source["contains_keys"];
	        this.has_focus = source["has_focus"];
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

export namespace pefile {
	
	export class Dependency {
	    name: string;
	    version?: string;
	    arch?: string;
	    public_key_token?: string;
	
	    static createFrom(source: any = {}) {
	        return new Dependency(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.arch = source["arch"];
	        this.public_key_token = source["public_key_token"];
	    }
	}
	export class Info {
	    machine: string;
	    is64: boolean;
	    is_dll: boolean;
	    subsystem?: string;
	    is_dotnet?: boolean;
	    imports?: string[];
	    delay_imports?: string[];
	    version?: string;
	    product_version?: string;
	    strings?: Record<string, string>;
	    manifest?: string;
	    has_signature?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.machine = source["machine"];
	        this.is64 = source["is64"];
	        this.is_dll = source["is_dll"];
	        this.subsystem = source["subsystem"];
	        this.is_dotnet = source["is_dotnet"];
	        this.imports = source["imports"];
	        this.delay_imports = source["delay_imports"];
	        this.version = source["version"];
	        this.product_version = source["product_version"];
	        this.strings = source["strings"];
	        this.manifest = source["manifest"];
	        this.has_signature = source["has_signature"];
	    }
	}
	export class Manifest {
	    dependencies?: Dependency[];
	    execution_level?: string;
	    dpi_aware?: string;
	    active_code_page?: string;
	    long_path_aware?: string;
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dependencies = this.convertValues(source["dependencies"], Dependency);
	        this.execution_level = source["execution_level"];
	        this.dpi_aware = source["dpi_aware"];
	        this.active_code_page = source["active_code_page"];
	        this.long_path_aware = source["long_path_aware"];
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

export namespace snapshot {
	
	export class CollectorRun {
	    name: string;
	    duration_ms: number;
	    entities: number;
	    status: string;
	    error?: string;
	    needs_admin?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CollectorRun(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.duration_ms = source["duration_ms"];
	        this.entities = source["entities"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.needs_admin = source["needs_admin"];
	    }
	}
	export class Entity {
	    key: string;
	    category: string;
	    kind: string;
	    name: string;
	    version?: string;
	    publisher?: string;
	    arch?: string;
	    source?: string;
	    attrs?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Entity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.category = source["category"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.publisher = source["publisher"];
	        this.arch = source["arch"];
	        this.source = source["source"];
	        this.attrs = source["attrs"];
	    }
	}
	export class Host {
	    hostname: string;
	    domain?: string;
	    user?: string;
	    os_name?: string;
	    os_display_version?: string;
	    os_build?: string;
	    os_edition?: string;
	    os_install_type?: string;
	    arch: string;
	    process_arch: string;
	    elevated: boolean;
	    manufacturer?: string;
	    model?: string;
	
	    static createFrom(source: any = {}) {
	        return new Host(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostname = source["hostname"];
	        this.domain = source["domain"];
	        this.user = source["user"];
	        this.os_name = source["os_name"];
	        this.os_display_version = source["os_display_version"];
	        this.os_build = source["os_build"];
	        this.os_edition = source["os_edition"];
	        this.os_install_type = source["os_install_type"];
	        this.arch = source["arch"];
	        this.process_arch = source["process_arch"];
	        this.elevated = source["elevated"];
	        this.manufacturer = source["manufacturer"];
	        this.model = source["model"];
	    }
	}
	export class Warning {
	    collector: string;
	    level: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Warning(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.collector = source["collector"];
	        this.level = source["level"];
	        this.message = source["message"];
	    }
	}
	export class Snapshot {
	    schema: number;
	    tool: string;
	    tool_version: string;
	    // Go type: time
	    created_at: any;
	    label?: string;
	    host: Host;
	    collectors: CollectorRun[];
	    entities: Entity[];
	    warnings?: Warning[];
	    contains_keys?: boolean;
	    degraded?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema = source["schema"];
	        this.tool = source["tool"];
	        this.tool_version = source["tool_version"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.label = source["label"];
	        this.host = this.convertValues(source["host"], Host);
	        this.collectors = this.convertValues(source["collectors"], CollectorRun);
	        this.entities = this.convertValues(source["entities"], Entity);
	        this.warnings = this.convertValues(source["warnings"], Warning);
	        this.contains_keys = source["contains_keys"];
	        this.degraded = source["degraded"];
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

