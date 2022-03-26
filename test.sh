BUILD="./testing/gfind.test"

#Windows
GOOS=windows GOARCH=amd64 go build -o "$BUILD.exe" ./src/*.go
if [ "$?" == "0" ]; then 
    chmod +x "$BUILD.exe"
    echo "El binario de testing de Windows x64 fue creado con exito"
fi

#Linux
GOOS=linux GOARCH=amd64 go build -o "$BUILD.bin" ./src/*.go
if [ "$?" == "0" ]; then 
    chmod +x "$BUILD.bin"
    echo "El binario de testing de Linux x64 fue creado con exito"

    #Y ejecuto el Build
    $BUILD.bin
fi
