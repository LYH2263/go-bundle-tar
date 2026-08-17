package bundletar
import ("os"; "path/filepath")
type Writer struct { f *os.File; closed bool }
func Create(dir string) (*Writer, error) {
	f, err := os.Create(filepath.Join(dir, "bundle"))
	if err != nil { return nil, err }
	return &Writer{f: f}, nil
}
func (w *Writer) Write(p []byte) (int, error) { return w.f.Write(p) }
func (w *Writer) Close() error {
	if w.closed { return nil }
	_ = w.f.Close()
	w.closed = true
	return nil
}
