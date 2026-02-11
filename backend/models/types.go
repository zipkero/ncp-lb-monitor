package models

type CommonCode struct {
	Code     string `xml:"code" json:"code"`
	CodeName string `xml:"codeName" json:"codeName"`
}

type LoadBalancerInstance struct {
	LoadBalancerInstanceNo        string     `xml:"loadBalancerInstanceNo" json:"loadBalancerInstanceNo"`
	LoadBalancerName              string     `xml:"loadBalancerName" json:"loadBalancerName"`
	LoadBalancerDescription       string     `xml:"loadBalancerDescription" json:"loadBalancerDescription"`
	LoadBalancerDomain            string     `xml:"loadBalancerDomain" json:"loadBalancerDomain"`
	LoadBalancerIpList            []string   `xml:"loadBalancerIpList>loadBalancerIp" json:"loadBalancerIpList"`
	LoadBalancerType              CommonCode `xml:"loadBalancerType" json:"loadBalancerType"`
	LoadBalancerNetworkType       CommonCode `xml:"loadBalancerNetworkType" json:"loadBalancerNetworkType"`
	ThroughputType                CommonCode `xml:"throughputType" json:"throughputType"`
	IdleTimeout                   int        `xml:"idleTimeout" json:"idleTimeout"`
	RegionCode                    string     `xml:"regionCode" json:"regionCode"`
	VpcNo                         string     `xml:"vpcNo" json:"vpcNo"`
	SubnetNoList                  []string   `xml:"subnetNoList>subnetNo" json:"subnetNoList"`
	LoadBalancerInstanceStatus    CommonCode `xml:"loadBalancerInstanceStatus" json:"loadBalancerInstanceStatus"`
	LoadBalancerInstanceOperation CommonCode `xml:"loadBalancerInstanceOperation" json:"loadBalancerInstanceOperation"`
	CreateDate                    string     `xml:"createDate" json:"createDate"`
}

type LoadBalancerInstanceListResponse struct {
	XMLName                  struct{}               `xml:"getLoadBalancerInstanceListResponse"`
	RequestId                string                 `xml:"requestId" json:"requestId"`
	ReturnCode               string                 `xml:"returnCode" json:"returnCode"`
	ReturnMessage            string                 `xml:"returnMessage" json:"returnMessage"`
	TotalRows                int                    `xml:"totalRows" json:"totalRows"`
	LoadBalancerInstanceList []LoadBalancerInstance `xml:"loadBalancerInstanceList>loadBalancerInstance" json:"loadBalancerInstanceList"`
}

type TargetGroup struct {
	TargetGroupNo            string     `xml:"targetGroupNo" json:"targetGroupNo"`
	TargetGroupName          string     `xml:"targetGroupName" json:"targetGroupName"`
	TargetType               CommonCode `xml:"targetType" json:"targetType"`
	VpcNo                    string     `xml:"vpcNo" json:"vpcNo"`
	TargetGroupProtocolType  CommonCode `xml:"targetGroupProtocolType" json:"targetGroupProtocolType"`
	TargetGroupPort          int        `xml:"targetGroupPort" json:"targetGroupPort"`
	TargetGroupDescription   string     `xml:"targetGroupDescription" json:"targetGroupDescription"`
	UseStickySession         bool       `xml:"useStickySession" json:"useStickySession"`
	UseProxyProtocol         bool       `xml:"useProxyProtocol" json:"useProxyProtocol"`
	AlgorithmType            CommonCode `xml:"algorithmType" json:"algorithmType"`
	HealthCheckProtocolType  CommonCode `xml:"healthCheckProtocolType" json:"healthCheckProtocolType"`
	HealthCheckPort          int        `xml:"healthCheckPort" json:"healthCheckPort"`
	HealthCheckUrlPath       string     `xml:"healthCheckUrlPath" json:"healthCheckUrlPath"`
	HealthCheckHttpMethod    string     `xml:"healthCheckHttpMethod" json:"healthCheckHttpMethod"`
	HealthCheckCycle         int        `xml:"healthCheckCycle" json:"healthCheckCycle"`
	HealthCheckUpThreshold   int        `xml:"healthCheckUpThreshold" json:"healthCheckUpThreshold"`
	HealthCheckDownThreshold int        `xml:"healthCheckDownThreshold" json:"healthCheckDownThreshold"`
	LoadBalancerInstanceNo   string     `xml:"loadBalancerInstanceNo" json:"loadBalancerInstanceNo"`
	RegionCode               string     `xml:"regionCode" json:"regionCode"`
	CreateDate               string     `xml:"createDate" json:"createDate"`
}

type TargetGroupListResponse struct {
	XMLName         struct{}      `xml:"getTargetGroupListResponse"`
	RequestId       string        `xml:"requestId" json:"requestId"`
	ReturnCode      string        `xml:"returnCode" json:"returnCode"`
	ReturnMessage   string        `xml:"returnMessage" json:"returnMessage"`
	TotalRows       int           `xml:"totalRows" json:"totalRows"`
	TargetGroupList []TargetGroup `xml:"targetGroupList>targetGroup" json:"targetGroupList"`
}

type Target struct {
	TargetNo            string     `xml:"targetNo" json:"targetNo"`
	TargetName          string     `xml:"targetName" json:"targetName"`
	TargetIp            string     `xml:"targetIp" json:"targetIp"`
	HealthCheckStatus   CommonCode `xml:"healthCheckStatus" json:"healthCheckStatus"`
	HealthCheckResponse string     `xml:"healthCheckResponse" json:"healthCheckResponse"`
	TargetGroupNo       string     `xml:"targetGroupNo" json:"targetGroupNo"`
	TargetPort          int        `xml:"targetPort" json:"targetPort"`
	TargetDescription   string     `xml:"targetDescription" json:"targetDescription"`
}

type ServerInstance struct {
	ServerInstanceNo  string `xml:"serverInstanceNo" json:"serverInstanceNo"`
	ServerName        string `xml:"serverName" json:"serverName"`
	ServerDescription string `xml:"serverDescription" json:"serverDescription"`
	PrivateIp         string `xml:"privateIp" json:"privateIp"`
}

type TargetListResponse struct {
	XMLName       struct{} `xml:"getTargetListResponse"`
	RequestId     string   `xml:"requestId" json:"requestId"`
	ReturnCode    string   `xml:"returnCode" json:"returnCode"`
	ReturnMessage string   `xml:"returnMessage" json:"returnMessage"`
	TotalRows     int      `xml:"totalRows" json:"totalRows"`
	TargetList    []Target `xml:"targetList>target" json:"targetList"`
}

type HealthCheckStatus struct {
	TargetNo           string     `xml:"targetNo" json:"targetNo"`
	ServerInstanceNo   string     `xml:"serverInstanceNo" json:"serverInstanceNo"`
	ServerName         string     `xml:"serverName" json:"serverName"`
	PrivateIp          string     `xml:"privateIp" json:"privateIp"`
	TargetPort         int        `xml:"targetPort" json:"targetPort"`
	TargetHealthStatus CommonCode `xml:"targetHealthStatus" json:"targetHealthStatus"`
	LastCheckedTime    string     `xml:"lastCheckedTime" json:"lastCheckedTime"`
}

type HealthCheckStatusResponse struct {
	XMLName               struct{}            `xml:"getHealthCheckStatusResponse"`
	RequestId             string              `xml:"requestId" json:"requestId"`
	ReturnCode            string              `xml:"returnCode" json:"returnCode"`
	ReturnMessage         string              `xml:"returnMessage" json:"returnMessage"`
	TotalRows             int                 `xml:"totalRows" json:"totalRows"`
	HealthCheckStatusList []HealthCheckStatus `xml:"healthCheckStatusList>healthCheckStatus" json:"healthCheckStatusList"`
}
