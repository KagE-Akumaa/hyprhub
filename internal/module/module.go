// Package module interface for different modules
package module

import "context"

type Module interface {
	Update(context.Context) error
}
