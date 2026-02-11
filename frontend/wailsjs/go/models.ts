export namespace models {
	
	export class CommonCode {
	    code: string;
	    codeName: string;
	
	    static createFrom(source: any = {}) {
	        return new CommonCode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.codeName = source["codeName"];
	    }
	}
	export class HealthCheckStatus {
	    targetNo: string;
	    serverInstanceNo: string;
	    serverName: string;
	    privateIp: string;
	    targetPort: number;
	    targetHealthStatus: CommonCode;
	    lastCheckedTime: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthCheckStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targetNo = source["targetNo"];
	        this.serverInstanceNo = source["serverInstanceNo"];
	        this.serverName = source["serverName"];
	        this.privateIp = source["privateIp"];
	        this.targetPort = source["targetPort"];
	        this.targetHealthStatus = this.convertValues(source["targetHealthStatus"], CommonCode);
	        this.lastCheckedTime = source["lastCheckedTime"];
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
	export class LoadBalancerInstance {
	    loadBalancerInstanceNo: string;
	    loadBalancerName: string;
	    loadBalancerDescription: string;
	    loadBalancerDomain: string;
	    loadBalancerIpList: string[];
	    loadBalancerType: CommonCode;
	    loadBalancerNetworkType: CommonCode;
	    throughputType: CommonCode;
	    idleTimeout: number;
	    regionCode: string;
	    vpcNo: string;
	    subnetNoList: string[];
	    loadBalancerInstanceStatus: CommonCode;
	    loadBalancerInstanceOperation: CommonCode;
	    createDate: string;
	
	    static createFrom(source: any = {}) {
	        return new LoadBalancerInstance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loadBalancerInstanceNo = source["loadBalancerInstanceNo"];
	        this.loadBalancerName = source["loadBalancerName"];
	        this.loadBalancerDescription = source["loadBalancerDescription"];
	        this.loadBalancerDomain = source["loadBalancerDomain"];
	        this.loadBalancerIpList = source["loadBalancerIpList"];
	        this.loadBalancerType = this.convertValues(source["loadBalancerType"], CommonCode);
	        this.loadBalancerNetworkType = this.convertValues(source["loadBalancerNetworkType"], CommonCode);
	        this.throughputType = this.convertValues(source["throughputType"], CommonCode);
	        this.idleTimeout = source["idleTimeout"];
	        this.regionCode = source["regionCode"];
	        this.vpcNo = source["vpcNo"];
	        this.subnetNoList = source["subnetNoList"];
	        this.loadBalancerInstanceStatus = this.convertValues(source["loadBalancerInstanceStatus"], CommonCode);
	        this.loadBalancerInstanceOperation = this.convertValues(source["loadBalancerInstanceOperation"], CommonCode);
	        this.createDate = source["createDate"];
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
	export class Target {
	    targetNo: string;
	    targetName: string;
	    targetIp: string;
	    healthCheckStatus: CommonCode;
	    healthCheckResponse: string;
	    targetGroupNo: string;
	    targetPort: number;
	    targetDescription: string;
	
	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targetNo = source["targetNo"];
	        this.targetName = source["targetName"];
	        this.targetIp = source["targetIp"];
	        this.healthCheckStatus = this.convertValues(source["healthCheckStatus"], CommonCode);
	        this.healthCheckResponse = source["healthCheckResponse"];
	        this.targetGroupNo = source["targetGroupNo"];
	        this.targetPort = source["targetPort"];
	        this.targetDescription = source["targetDescription"];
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
	export class TargetGroup {
	    targetGroupNo: string;
	    targetGroupName: string;
	    targetType: CommonCode;
	    vpcNo: string;
	    targetGroupProtocolType: CommonCode;
	    targetGroupPort: number;
	    targetGroupDescription: string;
	    useStickySession: boolean;
	    useProxyProtocol: boolean;
	    algorithmType: CommonCode;
	    healthCheckProtocolType: CommonCode;
	    healthCheckPort: number;
	    healthCheckUrlPath: string;
	    healthCheckHttpMethod: string;
	    healthCheckCycle: number;
	    healthCheckUpThreshold: number;
	    healthCheckDownThreshold: number;
	    loadBalancerInstanceNo: string;
	    regionCode: string;
	    createDate: string;
	
	    static createFrom(source: any = {}) {
	        return new TargetGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targetGroupNo = source["targetGroupNo"];
	        this.targetGroupName = source["targetGroupName"];
	        this.targetType = this.convertValues(source["targetType"], CommonCode);
	        this.vpcNo = source["vpcNo"];
	        this.targetGroupProtocolType = this.convertValues(source["targetGroupProtocolType"], CommonCode);
	        this.targetGroupPort = source["targetGroupPort"];
	        this.targetGroupDescription = source["targetGroupDescription"];
	        this.useStickySession = source["useStickySession"];
	        this.useProxyProtocol = source["useProxyProtocol"];
	        this.algorithmType = this.convertValues(source["algorithmType"], CommonCode);
	        this.healthCheckProtocolType = this.convertValues(source["healthCheckProtocolType"], CommonCode);
	        this.healthCheckPort = source["healthCheckPort"];
	        this.healthCheckUrlPath = source["healthCheckUrlPath"];
	        this.healthCheckHttpMethod = source["healthCheckHttpMethod"];
	        this.healthCheckCycle = source["healthCheckCycle"];
	        this.healthCheckUpThreshold = source["healthCheckUpThreshold"];
	        this.healthCheckDownThreshold = source["healthCheckDownThreshold"];
	        this.loadBalancerInstanceNo = source["loadBalancerInstanceNo"];
	        this.regionCode = source["regionCode"];
	        this.createDate = source["createDate"];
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

