//go:build !linux && !windows

package main

import "errors"

var errMiniMapUnsupported = errors.New("the mini map isn't available on this system")

func preferX11() {}

func miniWindowArea() (screenRect, float64, error) { return screenRect{}, 1, errMiniMapUnsupported }
func miniWindowEnter(screenRect) error             { return errMiniMapUnsupported }
func miniWindowMove(screenRect) error              { return errMiniMapUnsupported }
func miniWindowLeave() error                       { return errMiniMapUnsupported }
