package auth

import (
	"fmt"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/loginview"
	"github.com/0xdevelop/fltk2go/uikit/navigationbar"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func BuildView(parent *view.UIView) view.Viewable {
	navBar := navigationbar.NewUINavigationBar(&foundation.Rect{X: 0, Y: 0, Width: 400, Height: 44})
	navItem := navigationbar.NewUINavigationItem("Login")

	helpBtn := navigationbar.NewUIBarButtonItem("Help", func() {
		fmt.Println("Help clicked")
	})
	navItem.RightBarButtonItems = []*navigationbar.UIBarButtonItem{helpBtn}

	navBar.SetItem(navItem)
	parent.AddSubview(navBar)

	lv := loginview.NewLoginView(&foundation.Rect{X: 0, Y: 44, Width: 400, Height: 316})
	lv.OnLoginClick(func(username, password string) {
		fmt.Printf("Login Clicked! Username: %s, Password: %s\n", username, password)
	})

	parent.AddSubview(lv)

	return nil
}
