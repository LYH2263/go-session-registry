            package registry

            import (
	"runtime"
	"sync/atomic"
)

            type Registry struct {
            	count atomic.Int64
            }

            func New() *Registry { return &Registry{} }

            func (r *Registry) Register() {
            	cur := r.count.Load()
            	runtime.Gosched()
            	r.count.Store(cur + 1)
            }

            func (r *Registry) Len() int { return int(r.count.Load()) }

