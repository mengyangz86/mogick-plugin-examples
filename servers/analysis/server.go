package analysis

import (
	"errors"
	"example.org/mogick-examples/servers/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"os"
)

type fileInput struct {
	File string `json:"file"`
}
type column struct {
	File     string `json:"file"`
	Variable string `json:"variable"`
}
type interval struct {
	File     string  `json:"file"`
	Variable string  `json:"variable"`
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
}
type comparison struct {
	Baseline  string  `json:"baseline"`
	Optimized string  `json:"optimized"`
	Variable  string  `json:"variable"`
	Target    float64 `json:"target"`
}

func New(root *os.Root, compare bool) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "simulation", Version: "1.0.0"}, nil)
	if compare {
		tools.Register(s, "compare_responses", "比较零初值正阶跃的超调量、10% 至 90% 上升时间和 ±2% 调节时间", func(in comparison) (any, error) {
			a, err := load(root, in.Baseline, in.Variable)
			if err != nil {
				return nil, err
			}
			b, err := load(root, in.Optimized, in.Variable)
			if err != nil {
				return nil, err
			}
			if len(a) != len(b) {
				return nil, errors.New("采样点数量不同")
			}
			for i := range a {
				if a[i].Time != b[i].Time {
					return nil, errors.New("两组采样时间不一致")
				}
			}
			x, err := response(a, in.Target)
			if err != nil {
				return nil, err
			}
			y, err := response(b, in.Target)
			if err != nil {
				return nil, err
			}
			return map[string]any{"baseline": x, "optimized": y, "target": in.Target, "variable": in.Variable, "points": len(a), "end_s": a[len(a)-1].Time}, nil
		})
		return s
	}
	tools.Register(s, "list_variables", "列出 CSV 中除 time 外的变量", func(in fileInput) (any, error) {
		cols, _, err := readSeries(root, in.File, "")
		return map[string]any{"variables": cols}, err
	})
	tools.Register(s, "calculate_statistics", "计算指定变量的最小值、最大值、样本均值和均方根", func(in column) (any, error) {
		a, err := load(root, in.File, in.Variable)
		if err != nil {
			return nil, err
		}
		return stats(a), nil
	})
	tools.Register(s, "find_extrema", "查询极值及首次出现时间（秒）", func(in column) (any, error) {
		a, err := load(root, in.File, in.Variable)
		if err != nil {
			return nil, err
		}
		lo, hi := a[0], a[0]
		for _, p := range a {
			if p.Value < lo.Value {
				lo = p
			}
			if p.Value > hi.Value {
				hi = p
			}
		}
		return map[string]point{"minimum": lo, "maximum": hi}, nil
	})
	tools.Register(s, "extract_interval", "按秒提取闭区间内的采样点，最多 1000 行", func(in interval) (any, error) {
		a, err := load(root, in.File, in.Variable)
		if err != nil {
			return nil, err
		}
		var points []point
		for _, p := range a {
			if p.Time >= in.Start && p.Time <= in.End {
				points = append(points, p)
				if len(points) > 1000 {
					return nil, errors.New("超过 1000 行，请缩小区间")
				}
			}
		}
		if len(points) == 0 {
			return nil, errors.New("区间内无采样点")
		}
		return map[string]any{"points": points}, nil
	})
	return s
}
