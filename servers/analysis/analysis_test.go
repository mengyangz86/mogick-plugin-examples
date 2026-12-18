package analysis

import (
	"math"
	"os"
	"testing"
)

// 从 CSV 到统计量和阶跃指标的结果必须可复算，非法输入不得产生误导性报告。
func TestSeries(t *testing.T) {
	dir := t.TempDir()
	for name, csv := range map[string]string{"s": "time,rpm\n0,0\n1,3\n2,4\n", "bad": "time,rpm\n0,0\n0,3\n", "inf": "time,rpm\n0,NaN\n"} {
		if err := os.WriteFile(dir+"/"+name+".csv", []byte(csv), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := load(root, "s.csv", "rpm")
	if err != nil {
		t.Fatal(err)
	}
	st := stats(s)
	if st.Max != 4 || st.Min != 0 || st.Mean != 7.0/3 || math.Abs(st.RMS-math.Sqrt(25.0/3)) > 1e-10 {
		t.Fatal(st)
	}
	for _, file := range []string{"bad.csv", "../s.csv", "inf.csv", "s.txt"} {
		if _, err := load(root, file, "rpm"); err == nil {
			t.Fatal(file)
		}
	}
	if _, err := load(root, "s.csv", "absent"); err == nil {
		t.Fatal("缺失列")
	}
}

// 必须取最后一次越界后的稳定区间，未达阈值时保留空值。
func TestResponse(t *testing.T) {
	s := []point{{0, 0}, {1, 10}, {2, 90}, {3, 110}, {4, 100}, {5, 104}, {6, 100}, {7, 100}}
	m, err := response(s, 100)
	if err != nil || m.Overshoot != 10 || m.Rise == nil || *m.Rise != 1 || m.Settling == nil || *m.Settling != 6 {
		t.Fatal(m, err)
	}
	m, err = response(s[:2], 100)
	if err != nil || m.Settling != nil || m.Rise != nil {
		t.Fatal(m)
	}
	if _, err = response(s, 0); err == nil {
		t.Fatal("目标值必须大于零")
	}
}
