package checkpoint_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-checkpoint/internal/checkpoint")
func TestCreateDoesNotTruncateData(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "data")
	if err := os.WriteFile(dataPath, []byte("KEEP"), 0644); err != nil { t.Fatal(err) }
	if err := checkpoint.Create(dir, []byte("snap")); err != nil { t.Fatal(err) }
	b, _ := os.ReadFile(dataPath)
	if string(b) != "KEEP" { t.Fatalf("data=%q", b) }
}
