package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var wg sync.WaitGroup

var (
	MultiplesArchivos   bool
	Verborse            bool
	CantidadEncontrados = new(int32)
)

func main() {

	flag.BoolVar(&MultiplesArchivos, "m", false, "Que busque todos los archivos que concidan con la condicion (de manera predeterminada es solo uno)")
	flag.BoolVar(&Verborse, "v", false, "Mostrar todo las operacion internas del programa")
	flag.Parse()

	if flag.NArg() != 2 {
		fmt.Println("Se necesitan 2 argumentos, el patron que se quiere buscar y en que directorio se quiere buscar")
		os.Exit(1)
	}

	go buscar(flag.Arg(0), flag.Arg(1))
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	}()

	time.Sleep(1 * time.Second)
	wg.Wait()

	if *CantidadEncontrados == 0 {
		fmt.Println("> Archivo no encontrado: ", *CantidadEncontrados)
		os.Exit(1)
	}

	fmt.Println("> Cantidad de archivos: ", *CantidadEncontrados)
}

func buscar(file, dirDondeBuscar string) {

	wg.Add(1)
	defer wg.Done()

	infos, err := os.ReadDir(dirDondeBuscar)
	if err != nil {
		fmt.Printf("Error: no se pudo leer el directorio: %s\n", err.Error())
		go buscar(file, dirDondeBuscar)
		return
	}

	for _, info := range infos {

		if strings.Contains(info.Name(), file) {

			fmt.Println("> Archivo encontrado", filepath.Join(dirDondeBuscar, info.Name()))
			atomic.AddInt32(CantidadEncontrados, 1)

			if MultiplesArchivos {
				return
			} else {
				os.Exit(0)
			}
		}

		if info.IsDir() {
			if Verborse {
				fmt.Println(runtime.NumGoroutine(), "-", "Buscando ahora en: ", filepath.Join(dirDondeBuscar, info.Name()))
			}

			go buscar(file, filepath.Join(dirDondeBuscar, info.Name()))
		}
	}

	if Verborse {
		fmt.Println("Termine de buscar en:", dirDondeBuscar)
	}
}
