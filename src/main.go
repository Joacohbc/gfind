package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
)

var wg sync.WaitGroup

var (
	CantidadEncontrados = new(int32)
	CantidadDirTotal    = new(int32)
	CantidadFileTotal   = new(int32)
	ActualTime          = time.Now()
)

var findCmd cobra.Command = cobra.Command{
	Use:   "gfind",
	Short: "Busca ficheros que encajen con un patron en el directorio indicado",
	Long:  "",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) != 2 {
			fmt.Printf("Error,: se debe ingresar el patron y el directorio de busqueda")
			os.Exit(1)
		}

		var file string = args[0]
		var dirDondeBuscar string = args[1]

		infos, err := os.ReadDir(dirDondeBuscar)
		if err != nil {
			fmt.Println("Error: se omite el directorio", dirDondeBuscar, "por el error:", err.Error())
		}

		cola := []string{}
		for _, info := range infos {

			if strings.Contains(info.Name(), file) {
				fmt.Println("> Archivo encontrado:", filepath.Join(dirDondeBuscar, info.Name()))
				atomic.AddInt32(CantidadEncontrados, 1)
			}

			if info.IsDir() {
				cola = append(cola, filepath.Join(dirDondeBuscar, info.Name()))
				atomic.AddInt32(CantidadDirTotal, 1)
			}

			atomic.AddInt32(CantidadFileTotal, 1)
		}

		wg.Add(len(cola))

		for _, v := range cola {
			analizarUnDir(file, v)
		}

		wg.Wait()

		fmt.Println("")
		fmt.Println("Resumen de la busqueda:")
		if *CantidadEncontrados == 0 {
			fmt.Println("- Archivo no encontrado:", *CantidadEncontrados)
		} else {
			fmt.Println("- Cantidad de archivos:", *CantidadEncontrados)
		}

		fmt.Println("- Directorio analizados:", *CantidadDirTotal)
		fmt.Println("- Archivos analizados:", *CantidadFileTotal)
		fmt.Println("- Tiempo total:", time.Since(ActualTime))

	},
}

func init() {
	// /findCmd.Flags().BoolP("verbose", "v", false, "Mostrar todos los directorios en los que se esta buscando")
}

func main() {
	err := findCmd.Execute()
	if err != nil {
		fmt.Println("Error:", err.Error())
		os.Exit(1)
	}
}

func analizarUnDir(file, dirDondeBuscar string) {
	go func() {
		defer wg.Done()
		//fmt.Println(runtime.NumGoroutine(), "-", "Buscando ahora en: ", dirDondeBuscar)
		err := filepath.WalkDir(dirDondeBuscar, func(path string, i fs.DirEntry, err error) error {

			if err != nil {
				return err
			}

			if strings.Contains(i.Name(), file) {
				fmt.Println("> Archivo encontrado:", filepath.Join(path))
				atomic.AddInt32(CantidadEncontrados, 1)
				return nil
			}

			if i.IsDir() {
				//fmt.Println("Directorio analizado: ", path)
				atomic.AddInt32(CantidadDirTotal, 1)
			}

			atomic.AddInt32(CantidadFileTotal, 1)
			return nil
		})

		if err != nil {
			fmt.Println("Error: se omite el directorio", dirDondeBuscar, "por el error:", err.Error())
		}
		//fmt.Println(runtime.NumGoroutine(), "-", "Busqueda terminada en: ", dirDondeBuscar)
	}()
}
