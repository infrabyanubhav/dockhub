package models

type containers struct {
	index int
}

var index containers

func (c *containers) ReadIndex() {

	index = containers{
		c.index,
	}

}
