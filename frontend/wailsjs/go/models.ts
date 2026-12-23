export namespace main {
	
	export class ActivateInfo {
	    command: string;
	    venvPython: string;
	
	    static createFrom(source: any = {}) {
	        return new ActivateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.venvPython = source["venvPython"];
	    }
	}
	export class ProjectVersionInfo {
	    dir: string;
	    file: string;
	    version: string;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProjectVersionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.file = source["file"];
	        this.version = source["version"];
	        this.exists = source["exists"];
	    }
	}
	export class ShellInitInfo {
	    rcPath: string;
	    snippet: string;
	    applied: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ShellInitInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rcPath = source["rcPath"];
	        this.snippet = source["snippet"];
	        this.applied = source["applied"];
	    }
	}
	export class Status {
	    pyenvFound: boolean;
	    pyenvBin: string;
	    pyenvRoot: string;
	    pyenvVersion: string;
	    globalVersion: string;
	    platform: string;
	    arch: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pyenvFound = source["pyenvFound"];
	        this.pyenvBin = source["pyenvBin"];
	        this.pyenvRoot = source["pyenvRoot"];
	        this.pyenvVersion = source["pyenvVersion"];
	        this.globalVersion = source["globalVersion"];
	        this.platform = source["platform"];
	        this.arch = source["arch"];
	        this.error = source["error"];
	    }
	}
	export class VenvRequest {
	    baseVersion: string;
	    target: string;
	    packages: string[];
	
	    static createFrom(source: any = {}) {
	        return new VenvRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseVersion = source["baseVersion"];
	        this.target = source["target"];
	        this.packages = source["packages"];
	    }
	}

}

export namespace pyenv {
	
	export class InstallMethod {
	    kind: string;
	    label: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new InstallMethod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.label = source["label"];
	        this.command = source["command"];
	    }
	}
	export class ManageInfo {
	    kind: string;
	    root: string;
	
	    static createFrom(source: any = {}) {
	        return new ManageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.root = source["root"];
	    }
	}
	export class Version {
	    name: string;
	    path: string;
	    global: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.global = source["global"];
	    }
	}

}

export namespace settings {
	
	export class Settings {
	    pyenvRoot: string;
	    venvsDir: string;
	    theme: string;
	    importedVenvs: string[];
	    updateFeed: string;
	    pipIndexUrl: string;
	    pythonBuildMirror: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pyenvRoot = source["pyenvRoot"];
	        this.venvsDir = source["venvsDir"];
	        this.theme = source["theme"];
	        this.importedVenvs = source["importedVenvs"];
	        this.updateFeed = source["updateFeed"];
	        this.pipIndexUrl = source["pipIndexUrl"];
	        this.pythonBuildMirror = source["pythonBuildMirror"];
	    }
	}

}

export namespace update {
	
	export class Info {
	    configured: boolean;
	    hasUpdate: boolean;
	    current: string;
	    latest: string;
	    url: string;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.hasUpdate = source["hasUpdate"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.url = source["url"];
	        this.notes = source["notes"];
	    }
	}

}

export namespace venv {
	
	export class Package {
	    name: string;
	    version: string;
	    kind: string;
	    distInfo: string;
	
	    static createFrom(source: any = {}) {
	        return new Package(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.kind = source["kind"];
	        this.distInfo = source["distInfo"];
	    }
	}
	export class Venv {
	    name: string;
	    path: string;
	    baseVersion: string;
	    systemSite: boolean;
	    linked: number;
	    imported: boolean;
	    pythonMissing: boolean;
	    baseMissing: boolean;
	    brokenLinks: number;
	    requirements: string;
	
	    static createFrom(source: any = {}) {
	        return new Venv(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.baseVersion = source["baseVersion"];
	        this.systemSite = source["systemSite"];
	        this.linked = source["linked"];
	        this.imported = source["imported"];
	        this.pythonMissing = source["pythonMissing"];
	        this.baseMissing = source["baseMissing"];
	        this.brokenLinks = source["brokenLinks"];
	        this.requirements = source["requirements"];
	    }
	}

}

