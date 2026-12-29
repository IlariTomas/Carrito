#!/bin/sh
API_URL="http://host.docker.internal:8080/products"

cargar() {
  if curl -sS -f -o /dev/null "$API_URL" \
    --data-urlencode "nombre_producto=$1" \
    --data-urlencode "descripcion=$2" \
    --data-urlencode "precio=$3" \
    --data-urlencode "stock=$4" \
    --data-urlencode "categoria=$5" \
    --data-urlencode "imagen=$6"
  then echo "OK: $1"
  else echo "ERROR: $1"
  fi
}

cargar "Monitor Gamer Samsung 27 pulgadas" "Monitor Full HD de 27 pulgadas con alta tasa de refresco." 180000.00 80 Monitores "https://images.samsung.com/is/image/samsung/p6pim/ar/ls27cg552elxzb/gallery/ar-odyssey-g5-g55c-ls27cg552elxzb-539881465?$ORIGIN_PNG$"
cargar "Monitor LG UltraWide 29 pulgadas" "Monitor ultrawide ideal para productividad y gaming." 220000.00 60 Monitores "https://www.lg.com/content/dam/channel/wcms/ar/images/monitores/29wp500-b_awp_essp_ar_c/gallery/desktop-01.jpg"
cargar "Mouse Logitech G502 Hero" "Mouse gamer con sensor de alta precisión y botones programables." 45000.00 150 Perifericos "https://resource.logitech.com/content/dam/logitech/en/products/mice/g502-hero/g502-hero-gallery-1.png"
cargar "Auriculares HyperX Cloud II" "Auriculares gamer con sonido envolvente y micrófono integrado." 85000.00 90 Perifericos "https://row.hyperx.com/cdn/shop/products/hyperx_cloud_ii_red_1_main.jpg"
cargar "Auriculares Logitech G435" "Auriculares inalámbricos livianos con micrófono integrado." 65000.00 100 Perifericos "https://resource.logitechg.com/content/dam/gaming/en/products/g435/g435-gallery-1.png"
cargar "Teclado Logitech G213" "Teclado gamer con iluminación RGB y teclas resistentes." 55000.00 75 Perifericos "https://resource.logitechg.com/content/dam/gaming/en/products/g213/g213-gallery-1.png"
cargar "Mousepad Gamer XL" "Mousepad de gran tamaño con superficie optimizada para gaming." 12000.00 200 Perifericos "https://m.media-amazon.com/images/I/71Q5y3gJ9TL.jpg"
cargar "Memoria RAM Kingston Fury 16GB DDR4" "Memoria RAM de 16GB para mejorar el rendimiento del equipo." 65000.00 100 Componentes "https://media.kingston.com/kingston/hero/ktc-memory-ddr4-fury-beast-black-1-zm-lg.jpg"
cargar "SSD Kingston NV2 1TB" "Disco sólido NVMe de 1TB para almacenamiento de alta velocidad." 110000.00 80 Almacenamiento "https://m.media-amazon.com/images/I/61bX0fP6pWL.jpg"
cargar "Disco rígido Seagate 2TB" "Disco duro interno de 2TB para almacenamiento de archivos." 95000.00 70 Almacenamiento "https://www.seagate.com/content/dam/seagate/migrated-assets/www-content/products/internal-hard-drives/barracuda-3-5/images/barracuda-3-5-inch-hdd-front.png"
cargar "Placa de video NVIDIA RTX 4060" "Placa gráfica de 8GB ideal para gaming y creación de contenido." 450000.00 30 Componentes "https://m.media-amazon.com/images/I/71p5VfU4W8L.jpg"
cargar "Procesador AMD Ryzen 5 5600" "Procesador de 6 núcleos y 12 hilos para gaming y productividad." 1800