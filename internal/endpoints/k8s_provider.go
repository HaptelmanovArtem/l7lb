package endpoints

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	discoveryV1 "k8s.io/api/discovery/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var (
	errK8sClientsetRequired = errors.New("k8s client set is required")
	errServicePortNotExists = errors.New("requested port doesn't exist")
)

type K8sEndpointsProvider struct {
	clientSet *kubernetes.Clientset
}

func NewK8sEndpointsProvider(k8sClientSet *kubernetes.Clientset) (*K8sEndpointsProvider, error) {
	if k8sClientSet == nil {
		return nil, errK8sClientsetRequired
	}

	return &K8sEndpointsProvider{
		clientSet: k8sClientSet,
	}, nil
}

func (provider *K8sEndpointsProvider) Endpoints(ctx context.Context, service string) ([]*Endpoint, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	k8sService, namespace, k8sServicePort, err := parseK8sServiceHost(service)
	if err != nil {
		return nil, err
	}

	// TODO: maybe cache
	portName, err := findK8sServicePortName(provider.clientSet, ctx, k8sService, namespace, k8sServicePort)
	if err != nil {
		return nil, err
	}

	result, err := provider.clientSet.DiscoveryV1().EndpointSlices(namespace).List(ctx, v1.ListOptions{
		LabelSelector: discoveryV1.LabelServiceName + "=" + k8sService,
	})

	if err != nil {
		return nil, err
	}

	endpoints := []*Endpoint{}
	for _, item := range result.Items {
		var dPort string
		for _, p := range item.Ports {
			if *p.Name == portName {
				dPort = strconv.Itoa(int(*p.Port))
			}
		}

		if dPort == "" {
			return nil, fmt.Errorf("no destination port found from service => pod")
		}

		for _, end := range item.Endpoints {
			endpoints = append(endpoints, &Endpoint{
				Address: end.Addresses[0],
				Port:    dPort,
			})
		}
	}

	return endpoints, nil
}

func findK8sServicePortName(
	k8sClientSet *kubernetes.Clientset,
	ctx context.Context,
	service, namespace, servicePort string) (string, error) {
	parsedServicePort, err := strconv.Atoi(servicePort)
	if err != nil {
		return "", err
	}

	svc, err := k8sClientSet.CoreV1().Services(namespace).Get(ctx, service, v1.GetOptions{})
	if err != nil {
		return "", err
	}

	portName := ""
	found := false
	for _, p := range svc.Spec.Ports {
		if int(p.Port) == parsedServicePort {
			portName = p.Name
			found = true
			break
		}
	}

	if !found {
		return "", errServicePortNotExists
	}

	return portName, nil
}

func parseK8sServiceHost(host string) (string, string, string, error) {
	parsed, err := url.Parse(host)
	if err != nil {
		return "", "", "", err
	}

	hostname := parsed.Hostname()
	port := parsed.Port()
	if port == "" {
		port = "80"
	}

	parts := strings.Split(hostname, ".")

	if len(parts) >= 3 && parts[2] == "svc" {
		return parts[0], parts[1], port, nil
	}

	return "", "", "", fmt.Errorf("not k8s service provided")
}
