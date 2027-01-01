package main

// Linux is used for isolated tests only. Keep credentials in process memory.
func loadLANKey(string) []byte   { return nil }
func storeLANKey(string, []byte) {}
