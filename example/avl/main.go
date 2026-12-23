package main

import (
	"log"

	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/tree/avl"
)

func main() {

	tree := avl.New[int, int](compare.Any[int]) // create a  object

	log.Println("Put Set")
	tree.InsertIfAbsent(0, 0) // put key value into the tree
	tree.InsertIfAbsent(4, 4)
	tree.InsertIfAbsent(1, 1)
	tree.InsertIfAbsent(2, 2)
	tree.Upsert(3, 3)

	log.Println("Traverse")
	tree.Traverse(func(k, v int) bool {
		log.Println(k, v) // 0 0 1 1 2 2 3 3 4 4
		return true
	})

	log.Println("Get")
	log.Println(tree.Get(4)) // 4,true
	log.Println(tree.Get(5)) // nil,false

	iter := tree.Iterator() // create a the object of iterator

	log.Println("SeekToFirst")
	iter.SeekToFirst() // seek to the first item
	// range first to last
	for iter.Valid() {
		log.Println(iter.Value()) // 0 1 2 3 4
		iter.Next()
	}

	log.Println("SeekToLast")
	iter.SeekToLast() // seek to the last item
	// range last to first
	for iter.Valid() {
		log.Println(iter.Value()) // 4 3 2 1 0
		iter.Prev()
	}

	log.Println("Remove")
	log.Println(tree.Delete(2)) // 2, true
	log.Println(tree.Delete(2)) // <nil>, false

	iter.Next() // the pos of iter is before 0. so need call Next()
	for iter.Valid() {
		log.Println(iter.Value()) // 0 1 3 4
		iter.Next()
	}

	log.Println("SeekGE")
	log.Println(iter.SeekGE(3)) // true. exact key exists
	// range 3 to 4
	for iter.Valid() {
		log.Println(iter.Value()) // 3 4
		iter.Next()
	}

	log.Println("SeekLE")
	log.Println(iter.SeekLE(2)) // false. key 2 was removed, iterator lands on 1
	// range 1 to 0
	for iter.Valid() {
		log.Println(iter.Value()) // 1 0
		iter.Prev()
	}

	log.Println(tree.Get(2)) // nil,false
	tree.Upsert(0, 1)
	log.Println(tree.Get(0)) // 1, true

	tree.Clear() // clear all the data of tree
}
