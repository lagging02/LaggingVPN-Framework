export namespace core {
	
	export class AppSettings {
	    activeProfileId: string;
	    activeMode: string;
	    killSwitch: boolean;
	    dnsServer: string;
	    blockIpv6: boolean;
	    bridgeRouting: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activeProfileId = source["activeProfileId"];
	        this.activeMode = source["activeMode"];
	        this.killSwitch = source["killSwitch"];
	        this.dnsServer = source["dnsServer"];
	        this.blockIpv6 = source["blockIpv6"];
	        this.bridgeRouting = source["bridgeRouting"];
	    }
	}
	export class TunnelStatus {
	    state: string;
	    profileId: string;
	    profileName: string;
	    mode: string;
	    exitIp: string;
	    exitCountry: string;
	    latencyMs: number;
	    rxBytesPerSec: number;
	    txBytesPerSec: number;
	    totalRxBytes: number;
	    totalTxBytes: number;
	    // Go type: time
	    connectedAt?: any;
	    lastError?: string;
	
	    static createFrom(source: any = {}) {
	        return new TunnelStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.profileId = source["profileId"];
	        this.profileName = source["profileName"];
	        this.mode = source["mode"];
	        this.exitIp = source["exitIp"];
	        this.exitCountry = source["exitCountry"];
	        this.latencyMs = source["latencyMs"];
	        this.rxBytesPerSec = source["rxBytesPerSec"];
	        this.txBytesPerSec = source["txBytesPerSec"];
	        this.totalRxBytes = source["totalRxBytes"];
	        this.totalTxBytes = source["totalTxBytes"];
	        this.connectedAt = this.convertValues(source["connectedAt"], null);
	        this.lastError = source["lastError"];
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
	export class IPCResponse {
	    ok: boolean;
	    message?: string;
	    status?: TunnelStatus;
	    logs?: string[];
	
	    static createFrom(source: any = {}) {
	        return new IPCResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.status = this.convertValues(source["status"], TunnelStatus);
	        this.logs = source["logs"];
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
	
	export class PublicMode {
	    id: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new PublicMode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class PublicLocation {
	    id: string;
	    name: string;
	    region: string;
	    countryCode: string;
	    configured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PublicLocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.region = source["region"];
	        this.countryCode = source["countryCode"];
	        this.configured = source["configured"];
	    }
	}
	export class ClientCatalog {
	    locations: PublicLocation[];
	    modes: PublicMode[];
	    settings: core.AppSettings;
	
	    static createFrom(source: any = {}) {
	        return new ClientCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.locations = this.convertValues(source["locations"], PublicLocation);
	        this.modes = this.convertValues(source["modes"], PublicMode);
	        this.settings = this.convertValues(source["settings"], core.AppSettings);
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
	
	
	export class UpdateCheckResult {
	    currentVersion: string;
	    latestVersion: string;
	    available: boolean;
	    downloadUrl?: string;
	    sha256?: string;
	    notes?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.available = source["available"];
	        this.downloadUrl = source["downloadUrl"];
	        this.sha256 = source["sha256"];
	        this.notes = source["notes"];
	        this.error = source["error"];
	    }
	}

}

