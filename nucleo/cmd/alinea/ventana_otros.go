//go:build !windows

package main

// En Mac la ventana es la app Swift (mac/main.swift); aquí no hay ventana propia.
func abrirVentana(string, *puente) bool { return false }
func abrirModoApp(string) bool          { return false }
