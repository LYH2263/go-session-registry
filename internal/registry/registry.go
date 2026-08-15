            package registry

            import (
	"sync/atomic"
)

            type Registry struct {
            	count atomic.Int64
            }

            func New() *Registry { return &Registry{} }

            func (r *Registry) Register() {
	r.count.Add(1)
}

            func (r *Registry) Len() int { return int(r.count.Load()) }

