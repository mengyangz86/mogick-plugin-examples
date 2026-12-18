package analysis

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type point struct {
	Time  float64 `json:"time_s"`
	Value float64 `json:"value"`
}
type statistics struct {
	Count int     `json:"count"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Mean  float64 `json:"mean"`
	RMS   float64 `json:"rms"`
}

func readSeries(root *os.Root, file, variable string) ([]string, []point, error) {
	if filepath.Base(file) != file || !strings.HasSuffix(file, ".csv") || strings.ContainsAny(file, "/\\:") {
		return nil, nil, errors.New("仅允许数据目录内的 CSV 文件名")
	}
	fi, err := root.Lstat(file)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 8<<20 {
		return nil, nil, errors.New("文件不存在、不是普通文件或超过 8 MiB")
	}
	f, err := root.Open(file)
	if err != nil {
		return nil, nil, errors.New("无法读取 CSV")
	}
	defer f.Close()
	reader := csv.NewReader(io.LimitReader(f, 8<<20))
	cols, err := reader.Read()
	if err != nil || len(cols) < 2 {
		return nil, nil, errors.New("缺少时间列或变量列")
	}
	cols[0] = strings.TrimPrefix(cols[0], "\ufeff")
	if cols[0] != "time" {
		return nil, nil, errors.New("首列必须为 time（秒）")
	}
	seen := map[string]bool{}
	index := -1
	for j, name := range cols {
		if strings.TrimSpace(name) == "" || seen[name] {
			return nil, nil, errors.New("列名为空或重复")
		}
		seen[name] = true
		if j > 0 && name == variable {
			index = j
		}
	}
	if variable == "" {
		return cols[1:], nil, nil
	}
	if index < 0 {
		return nil, nil, errors.New("未找到指定变量，请核对列名")
	}
	var s []point
	for i := 2; ; i++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("第 %d 条记录格式不一致", i)
		}
		t, e1 := strconv.ParseFloat(row[0], 64)
		v, e2 := strconv.ParseFloat(row[index], 64)
		if e1 != nil || e2 != nil || math.IsNaN(t) || math.IsNaN(v) || math.IsInf(t, 0) || math.IsInf(v, 0) || len(s) > 0 && t <= s[len(s)-1].Time {
			return nil, nil, fmt.Errorf("第 %d 条记录数值无效或时间未严格递增", i)
		}
		s = append(s, point{t, v})
	}
	if len(s) == 0 {
		return nil, nil, errors.New("没有采样数据")
	}
	return cols[1:], s, nil
}
func load(root *os.Root, file, variable string) ([]point, error) {
	if variable == "" {
		return nil, errors.New("必须指定变量")
	}
	_, s, err := readSeries(root, file, variable)
	return s, err
}
func stats(s []point) statistics {
	st := statistics{Count: len(s), Min: s[0].Value, Max: s[0].Value}
	for _, p := range s {
		st.Min = min(st.Min, p.Value)
		st.Max = max(st.Max, p.Value)
		st.Mean += p.Value
		st.RMS = math.Hypot(st.RMS, p.Value)
	}
	st.Mean /= float64(len(s))
	st.RMS /= math.Sqrt(float64(len(s)))
	return st
}

type metrics struct {
	Overshoot float64  `json:"overshoot_pct"`
	Rise      *float64 `json:"rise_s"`
	Settling  *float64 `json:"settling_s"`
}

// 零初值正阶跃，按离散采样首次达到阈值计算，不插值。稳定区间至少含两个样本。
func response(s []point, target float64) (metrics, error) {
	var m metrics
	if target <= 0 || len(s) < 2 || s[0].Time != 0 || s[0].Value != 0 {
		return m, errors.New("需从 (0,0) 开始的正阶跃、至少两个采样点及正目标值")
	}
	low, lastOutside := -1, -1
	for i, p := range s {
		if low < 0 && p.Value >= target*0.1 {
			low = i
		}
		if low >= 0 && m.Rise == nil && p.Value >= target*0.9 {
			v := p.Time - s[low].Time
			m.Rise = &v
		}
		if math.Abs(p.Value-target) > target*0.02 {
			lastOutside = i
		}
		m.Overshoot = max(m.Overshoot, (p.Value-target)*100/target)
	}
	if lastOutside+2 < len(s) {
		m.Settling = &s[lastOutside+1].Time
	}
	return m, nil
}
