export interface CommonCode {
    code: string;
    codeName: string;
}

export interface LoadBalancer {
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
}

export interface Target {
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
}

export interface Server {
    targetNo: string;
    targetName: string;
    targetIp: string;
    healthCheckStatus: CommonCode;
    healthCheckResponse: string;
    targetGroupNo: string;
    targetPort: number;
    targetDescription: string;
}

export interface ServerInstance {
    serverInstanceNo: string;
    serverName: string;
    serverDescription: string;
    privateIp: string;
}

export interface HealthStatus {
    targetNo: string;
    serverInstanceNo: string;
    serverName: string;
    privateIp: string;
    targetPort: number;
    targetHealthStatus: CommonCode;
    lastCheckedTime: string;
}

export interface ConsoleLog {
    timestamp: string;
    type: 'success' | 'error' | 'info';
    message: string;
    detail?: string;
}