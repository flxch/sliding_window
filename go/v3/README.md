# Go Implementation of the Sliding Window Algorithm

Variant 3: Using a pool (`sync.Pool`) to recycle tree nodes.  The
current pool is untyped, i.e., the pool objects are of type `any` (the
empty interface).  This requires some extra work.  There will be
hopefully a generic pool (v2 of the sync package) eventually.


