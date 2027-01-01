package gbt2260_test

import (
	"reflect"
	"testing"

	"github.com/ppmoon/gbt2260"
)

func TestMunicipalityHierarchy(t *testing.T) {
	gbt := gbt2260.NewGBT2260()
	for _, tc := range []struct {
		code, province, city, area string
	}{
		{"110101", "北京市", "北京市", "东城区"},
		{"120101", "天津市", "天津市", "和平区"},
		{"310101", "上海市", "上海市", "黄浦区"},
		{"500101", "重庆市", "重庆市", "万州区"},
		{"500229", "重庆市", "重庆市", "城口县"},
		{"130104", "河北省", "石家庄市", "桥西区"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			provinceCode := tc.code[:2] + "0000"
			cityCode := tc.code[:4] + "00"
			want := []string{tc.province, tc.city, tc.area}
			for i, code := range []string{provinceCode, cityCode, tc.code} {
				if got := gbt.SearchGBT2260(code); !reflect.DeepEqual(got, want[:i+1]) {
					t.Errorf("SearchGBT2260(%q) = %v, want %v", code, got, want[:i+1])
				}
			}
			if got := gbt.GetCityByProvince(provinceCode)[cityCode]; got != tc.city {
				t.Errorf("%s city = %q, want %q", cityCode, got, tc.city)
			}
			if got := gbt.GetAreaByCity(cityCode)[tc.code]; got != tc.area {
				t.Errorf("%s area = %q, want %q", tc.code, got, tc.area)
			}
		})
	}
}
