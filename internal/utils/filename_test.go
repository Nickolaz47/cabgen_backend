package utils_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"Keeps Alphanumerics", "sample1", "sample1"},
		{"Replaces Spaces", "sample one", "sample_one"},
		{"Replaces Parentheses And Spaces", "B380.16 (CBAS1071)", "B380.16_CBAS1071"},
		{"Preserves Extension", "B380.16 (CBAS1071).fasta", "B380.16_CBAS1071.fasta"},
		{"Replaces Slashes", "a/b\\c", "a_b_c"},
		{"Replaces Special Chars", "a:b*c?d", "a_b_c_d"},
		{"Replaces Shell Metacharacters", "a;b&c$d'e`f(g)[h]{i}#j,k", "a_b_c_d_e_f_g_h_i_j_k"},
		{"Replaces Accented Chars", "amostra ação 01", "amostra_a_o_01"},
		{"Trims Outer Spaces", "  sample  ", "sample"},
		{"Empty String", "", ""},
		{"All Special Chars", " /\\:*?\"<>|() ", ""},
		{"Consecutive Spaces", "a  b", "a_b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, utils.SanitizeFilename(tt.in))
		})
	}
}
