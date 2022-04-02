# Gfind

Gfind es un comando que permite buscar archivos en un directorio de manera paralela mediante el uso de una gorutines para cada subdirectorio.

```bash
# Aqui un ejemplo de busqueda los archivos que contenga .mp3 en el directorio de HOME del usuario
gfind .mp3 ~/

Output:
> Archivo encontrado: /home/user/RickRoll.mp3

Resumen de la busqueda:
- Cantidad de archivos: 1049
- Directorio analizados: 11024
- Archivos analizados: 76563
- Tiempo total: 772.357139ms
```
