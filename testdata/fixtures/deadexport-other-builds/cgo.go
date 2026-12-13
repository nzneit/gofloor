package main

import "C"

import "example.com/otherbuilds/internal/work"

func init() { println(work.ForCgo()) }
