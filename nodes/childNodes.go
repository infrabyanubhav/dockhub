package nodes

type ContainerInformation struct {
	id     string
	port   uint16
	volume string
	ip     string
}

type ContainerNode struct {
	ContainerID []ContainerInformation
}

var List []ContainerNode

func (child *ContainerNode) CreateChild() {

	node := &ContainerNode{

		ContainerID: child.ContainerID,
	}

	List = append(List, *node)

}
