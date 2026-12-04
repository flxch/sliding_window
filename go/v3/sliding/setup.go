package sliding

import (
    "sync"
)


type setup[A any] struct {
    in   <-chan A
    op   Op[option[A]]
    pool sync.Pool
}


func newSetup[A any](in <-chan A, op Op[A]) *setup[A] {
    return &setup[A]{
        in:   in,
        op:   lift(op),
        // If the pool is empty, nil is returned.
        pool: sync.Pool{
            New: func() any { return nil },
        },
    }
}


func (S *setup[A]) get() *tree[A] {
    n := S.pool.Get()
    if n == nil {
        return nil
    }

    t, ok := n.(*tree[A])
    if !ok {
        panic("pool contains an object that is not a node")
    }
    t1, t2 := t.children()
    if !t1.isLeaf() {
        S.put(t1)
        t.left = nil
    }
    if !t2.isLeaf() {
        S.put(t2)
        t.right = nil
    }
    return t
}

func (S *setup[A]) put(t *tree[A]) {
    //t.data = nil
    S.pool.Put(t)
}
