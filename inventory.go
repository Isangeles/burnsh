/*
 * inventory.go
 *
 * Copyright 2021 Dariusz Sikora <dev@isangeles.pl>
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program; if not, write to the Free Software
 * Foundation, Inc., 51 Franklin Street, Fifth Floor, Boston,
 * MA 02110-1301, USA.
 *
 *
 */

package main

import (
	"errors"
	"fmt"

	"github.com/isangeles/flame/data/res/lang"
)

// inventoryDialog start CLI dialog for inventory.
func inventoryDialog() error {
	if activeGame == nil {
		msg := lang.Text("no_game_err")
		return errors.New(msg)
	}
	if activeGame.ActivePlayer() == nil {
		msg := lang.Text("no_pc_err")
		return errors.New(msg)
	}
	// List items.
	fmt.Printf("%s:\n", lang.Text("inventory_items"))
	items := make(map[string]int)
	for _, i := range activeGame.ActivePlayer().Inventory().Items() {
		items[lang.Text(i.ID())]++
	}
	for n, a := range items {
		fmt.Printf("%s x%d\n", n, a)
	}
	return nil
}
