package materials

import (
	"errors"
	"example.org/mogick-examples/servers/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"strings"
)

type material struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Density  float64 `json:"density_kg_m3"`
	Modulus  float64 `json:"elastic_modulus_GPa"`
	Source   string  `json:"source"`
}

var records = []material{
	{"6061-T6", "6061-T6 铝合金", "铝合金", 2700, 68.9, "https://asm.matweb.com/search/SpecificMaterial.asp?bassnum=MA6061T6"},
	{"304-annealed", "304 不锈钢（热加工退火棒材及锻件）", "不锈钢", 8000, 193, "https://matweb.com/search/DataSheet.aspx?MatGUID=edb229c36fc849628289705c796c4d89"},
}

type query struct {
	Query string `json:"query"`
}
type lookup struct {
	ID string `json:"id"`
}

func New() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "materials", Version: "1.0.0"}, nil)
	tools.Register(s, "list_material_categories", "列出示例材料分类", func(struct{}) (any, error) {
		return map[string]any{"categories": []string{"铝合金", "不锈钢"}}, nil
	})
	tools.Register(s, "search_material", "按牌号或中文分类检索材料", func(q query) (any, error) {
		hits := []material{}
		for _, m := range records {
			if strings.Contains(strings.ToLower(m.ID+" "+m.Name), strings.ToLower(strings.TrimSpace(q.Query))) {
				hits = append(hits, m)
			}
		}
		return map[string]any{"matches": hits}, nil
	})
	tools.Register(s, "get_material_properties", "按完整 id 查询室温参考数据及来源，非设计许用值", func(q lookup) (any, error) {
		for _, m := range records {
			if strings.EqualFold(m.ID, q.ID) {
				return map[string]any{"material": m, "condition": "室温典型值，仅供演示，不用于设计选材"}, nil
			}
		}
		return nil, errors.New("未收录此状态，请先调用 search_material")
	})
	return s
}
