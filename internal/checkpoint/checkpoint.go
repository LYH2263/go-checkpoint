package checkpoint
import ("os"; "path/filepath")
func Create(dir string, data []byte) error {
	dataPath := filepath.Join(dir, "data")
	if err := os.Truncate(dataPath, 0); err != nil { return err }
	ckpt := filepath.Join(dir, "ckpt.tmp")
	if err := os.WriteFile(ckpt, data, 0644); err != nil { return err }
	return os.Rename(ckpt, filepath.Join(dir, "ckpt"))
}
