package configuration

import (
	"errors"
	"fmt"

	"github.com/illidaris/assembly"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// ============================ register ============================

func (n *NacosCenter) RegisterMine(meta map[string]string) error {
	return n.RegisterServ(meta, n.ServiceName, n.GetPort())
}

func (n *NacosCenter) RegisterServ(meta map[string]string, srvname string, port uint64) error {
	param := vo.RegisterInstanceParam{
		Ip:          n.IP,
		Port:        port,
		Weight:      n.Weight,
		Enable:      n.Enable,
		Healthy:     n.Healthy,
		ClusterName: n.ClusterName,
		ServiceName: srvname,
		GroupName:   n.GroupName,
		Ephemeral:   n.Ephemeral,
		Metadata:    meta,
	}
	success, err := n.RegisterService(param)
	if err != nil {
		return err
	}
	if !success {
		return errors.New("RegisterServiceInstance failed")
	}
	return nil
}

func (n *NacosCenter) RegisterService(param vo.RegisterInstanceParam) (bool, error) {
	return n.NamingClient.RegisterInstance(param)
}

func (n *NacosCenter) DeRegisterMine() error {
	return n.DeRegisterServ(n.ServiceName, n.GetPort())
}

func (n *NacosCenter) DeRegisterServ(srvname string, port uint64) error {
	param := vo.DeregisterInstanceParam{
		Ip:          n.IP,
		Port:        port,
		Cluster:     n.ClusterName,
		ServiceName: srvname,
		GroupName:   n.GroupName,
		Ephemeral:   n.Ephemeral,
	}
	success, err := n.DeRegisterService(param)
	if err != nil {
		return err
	}
	if !success {
		return errors.New("DeRegisterServiceInstance failed")
	}
	return nil
}

func (n *NacosCenter) DeRegisterService(param vo.DeregisterInstanceParam) (bool, error) {
	return n.NamingClient.DeregisterInstance(param)
}

func (n *NacosCenter) UpdateMine() error {
	return n.UpdateServ(n.ServiceName, n.GetPort())
}

func (n *NacosCenter) UpdateServ(srvname string, port uint64) error {
	param := vo.UpdateInstanceParam{
		Ip:          n.IP,
		Port:        port,
		Weight:      n.Weight,
		Enable:      n.Enable,
		Healthy:     n.Healthy,
		ClusterName: n.ClusterName,
		ServiceName: srvname,
		GroupName:   n.GroupName,
		Ephemeral:   n.Ephemeral,
	}
	success, err := n.UpdateService(param)
	if err != nil {
		return err
	}
	if !success {
		return errors.New("UpdateServiceInstance failed")
	}
	return nil
}

func (n *NacosCenter) UpdateService(param vo.UpdateInstanceParam) (bool, error) {
	return n.NamingClient.UpdateInstance(param)
}

// =========================== other ===========================

func (n *NacosCenter) BatchRegisterService(param vo.BatchRegisterInstanceParam) (bool, error) {
	success, err := n.NamingClient.BatchRegisterInstance(param)
	if !success || err != nil {
		panic("BatchRegisterServiceInstance failed!" + err.Error())
	}
	fmt.Printf("BatchRegisterServiceInstance,param:%+v,result:%+v \n\n", param, success)
	return success, err
}

// =========================== discover ===========================
func (n *NacosCenter) DiscoverInstanceOne(group, service string, clusters ...string) (string, error) {
	if assembly.DebugSwitch() {
		result, err := n.DiscoverInstances(group, service, clusters...)
		if err != nil {
			return "", err
		}
		if len(result) == 0 {
			return "", errors.New("[DEBUG_MODE]no found instance")
		}
		return result[0], nil
	}
	instance, err := n.SelectOneHealthyInstance(vo.SelectOneHealthInstanceParam{
		GroupName:   group,
		ServiceName: service,
		Clusters:    clusters,
	})
	if err != nil {
		return "", err
	}
	if instance == nil {
		return "", errors.New("no found instance")
	}
	return fmt.Sprintf("%s:%d", instance.Ip, instance.Port), nil
}

func (n *NacosCenter) DiscoverInstances(group, service string, clusters ...string) ([]string, error) {
	result := []string{}
	instances, err := n.SelectAllInstances(vo.SelectAllInstancesParam{
		GroupName:   group,
		ServiceName: service,
		Clusters:    clusters,
	})
	if err != nil {
		return result, err
	}
	for _, instance := range instances {
		if assembly.DebugSwitch() && (instance.Ip != n.GetIP()) { // 过滤掉非本机的实例，避免在调试环境中访问到其他服务实例
			continue
		}
		result = append(result, fmt.Sprintf("%s:%d", instance.Ip, instance.Port))
	}
	return result, nil
}

func (n *NacosCenter) GetService(param vo.GetServiceParam) (model.Service, error) {
	return n.NamingClient.GetService(param)
}

func (n *NacosCenter) GetAllService(param vo.GetAllServiceInfoParam) (model.ServiceList, error) {
	return n.NamingClient.GetAllServicesInfo(param)
}

func (n *NacosCenter) SelectAllInstances(param vo.SelectAllInstancesParam) ([]model.Instance, error) {
	return n.NamingClient.SelectAllInstances(param)
}

func (n *NacosCenter) SelectInstances(param vo.SelectInstancesParam) ([]model.Instance, error) {
	return n.NamingClient.SelectInstances(param)
}

func (n *NacosCenter) SelectOneHealthyInstance(param vo.SelectOneHealthInstanceParam) (*model.Instance, error) {
	return n.NamingClient.SelectOneHealthyInstance(param)
}

func (n *NacosCenter) Subscribe(param *vo.SubscribeParam) {
	n.NamingClient.Subscribe(param)
}

func (n *NacosCenter) UnSubscribe(param *vo.SubscribeParam) {
	n.NamingClient.Unsubscribe(param)
}
