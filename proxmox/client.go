package proxmox

import (
	"encoding/json"
	"fmt"
	"kaki-tech/kt-prox-bot/config"
	"kaki-tech/kt-prox-bot/models"
	"net/http"
	"slices"
	"strings"
)

type ProxmoxClient struct {
	// Proxmox API URL
	ApiUrl string
	// Proxmox API Token
	Token string
}

func NewProxmoxClient(apiUrl string, token string) *ProxmoxClient {
	apiUrl = strings.TrimSuffix(apiUrl, "/")
	return &ProxmoxClient{ApiUrl: apiUrl, Token: token}
}

func (client *ProxmoxClient) StartNode(nodeName string) error {
	req, err := http.NewRequest("POST", fmt.Sprintf("%v/api2/json/nodes/%v/wakeonlan", client.ApiUrl, nodeName), nil)

	if err != nil {
		return err
	}

	req.Header.Add("Authorization", fmt.Sprintf("PVEAPIToken=%v", client.Token))
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return err
	}

	if res.StatusCode != 200 {
		return fmt.Errorf("error while starting the node %v", nodeName)
	}

	return nil
}

func (client *ProxmoxClient) StopNode(nodeName string) error {
	req, err := http.NewRequest("POST", fmt.Sprintf("%v/api2/json/nodes/%v/status?command=shutdown", client.ApiUrl, nodeName), nil)

	if err != nil {
		return err
	}

	req.Header.Add("Authorization", fmt.Sprintf("PVEAPIToken=%v", client.Token))
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return err
	}

	if res.StatusCode != 200 {
		return fmt.Errorf("error while starting the node %v", nodeName)
	}

	return nil
}

func (client *ProxmoxClient) GetStatus() ([]*models.KtNode, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%v/api2/json/cluster/status", client.ApiUrl), nil)

	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("PVEAPIToken=%v", client.Token))
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("error while getting the status of the cluster: %v", res.Status)
	}

	var status *ClusterStatus
	err = json.NewDecoder(res.Body).Decode(&status)

	if err != nil {
		return nil, err
	}

	ignoredNodes := strings.Split(config.GetVariable(config.ProxmoxIgnoredNodes), ",")

	var ktNodes []*models.KtNode
	for _, node := range status.Nodes {
		if node.Type == "node" && !slices.Contains(ignoredNodes, node.Name) {
			ktNodes = append(ktNodes, &models.KtNode{Name: node.Name, Online: node.Online == 1})
		}
	}

	return ktNodes, nil
}
