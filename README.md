# Proyecto de generacion masiva

Aplicacion que toma un listado CSV de clientes, busca por UUID y obtiene el indice Z de riesgo crediticio. Optimizada para manejo de gran volumen de datos (la base de clientes es un CSV de 4gb)


# Uso

1) gen_random.py genera un CSV de mas de 20 millones de registros con estados financieros aleatorios
2) ./build_index.sh genera la tabla de indices para tener los offsets de cada uuid
3) ./run.sh toma un uuid (el ultimo encontrado) y lo busca en el archivo CSV

# Notas

Se usaron las funciones de memory-mapping para no cargar ni el csv ni la tabla de indices en memoria
Se usaron goroutines para la generacion en batch de la tabla de indices