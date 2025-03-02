package proxmox

type ClusterNode struct {
	// Name of the node
	Name string `json:"name"`
	// Type of the node
	Type string `json:"type"`
	// Online status of the node
	Online int `json:"online"`
}

type ClusterStatus struct {
	// List of nodes in the cluster
	Nodes []*ClusterNode `json:"data"`
}
