package product

import "errors"

var ErrorProductAlreadyExist = errors.New("Product already exists")
var ErrorProductDoesNotExist = errors.New("Product does not exist")

func getProduct(id string) (Product, error) {
	product, ok := store[id]

	if !ok {
		return Product{}, ErrorProductDoesNotExist

	}
	return product, nil

}

func getAllProducts() []Product {
	products := []Product{}

	for _, product := range store {
		products = append(products, product)
	}
	return products
}

func createProduct(p Product) (Product, error) {

	_, ok := store[p.ID]

	if ok {
		return Product{}, ErrorProductAlreadyExist
	}

	store[p.ID] = p

	return p, nil

}

func updateProduct(p Product) (Product, error) {
	product, ok := store[p.ID]

	if !ok {
		return Product{}, ErrorProductDoesNotExist

	}

	product.NAME = p.NAME
	store[p.ID] = product

	return product, nil
}

func deleteProduct(id string) (Product, error) {
	product, ok := store[id]

	if !ok {
		return Product{}, ErrorProductDoesNotExist

	}

	delete(store, id)

	return product, nil
}
