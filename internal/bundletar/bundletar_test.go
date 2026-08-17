package bundletar_test
import ("testing"; "github.com/LYH2263/go-bundle-tar/internal/bundletar")
func TestCloseReturnsError(t *testing.T) {
	dir := t.TempDir()
	w, err := bundletar.Create(dir)
	if err != nil { t.Fatal(err) }
	_, _ = w.Write([]byte("x"))
	if err := w.Close(); err != nil { t.Fatal(err) }
	if err := w.Close(); err != bundletar.ErrClosed { t.Fatalf("err=%v", err) }
}
