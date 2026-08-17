package checkpoint
import ("os"; "path/filepath")
func Create(dir string, data []byte) error {
	ckpt := filepath.Join(dir, "ckpt.tmp")
	if err := os.WriteFile(ckpt, data, 0644); err != nil { return err }
	return os.Rename(ckpt, filepath.Join(dir, "ckpt"))
}
