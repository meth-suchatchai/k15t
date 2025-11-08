package k15t

import (
	"log"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type KubeClient interface {
	Client() *kubernetes.Clientset
}

type KubeClientConfig struct {
	PathConfig string
}

type defaultKubeClient struct {
	*kubernetes.Clientset
}

func (c *defaultKubeClient) Client() *kubernetes.Clientset {
	return c.Clientset
}

func StartKubernetesClient(config *KubeClientConfig) KubeClient {
	clicmd, err := clientcmd.BuildConfigFromFlags("", config.PathConfig)
	if err != nil {
		log.Fatal("cluster config err: ", err)
	}

	cliset, err := kubernetes.NewForConfig(clicmd)
	if err != nil {
		log.Fatal("kube-config err: ", err)
	}

	return &defaultKubeClient{cliset}
}

//func (c *defaultKubeClient) ListNamespaces(ctx context.Context, listOptions metav1.ListOptions) (*v1.NamespaceList, error) {
//	return c.CoreV1().Namespaces().List(ctx, listOptions)
//}

//func (c *defaultKubeClient) CreateNamespace(ctx context.Context, namespace string) error {
//	c.Clientset.CoreV1().Namespaces()
//	//c.Clientset.CoreV1().Namespaces().Create(ctx, &v1.Namespace(namespace), metav1.CreateOptions{})
//}
