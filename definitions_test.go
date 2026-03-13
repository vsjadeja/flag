package flag

import (
	"testing"
)

func TestKafkaSet_MutateTopic(t *testing.T) {
	cases := [...]struct {
		name  string
		flags KafkaSet
		in    string
		exp   string
	}{
		{``, KafkaSet{}, ``, ``},
		{``, KafkaSet{TopicsMap: map[string]string{`old_topic`: `new_topic`}}, `non-existent_topic`, `non-existent_topic`},
		{``, KafkaSet{TopicsMap: map[string]string{`old_topic`: `new_topic`}}, `old_topic`, `new_topic`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if out := c.flags.MutateTopic(c.in); out != c.exp {
				t.Errorf("\n\tFor: %s\n\tExp: %s\n\tGot: %s\n", c.in, c.exp, out)
			}
		})
	}
}
