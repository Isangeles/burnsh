/*
 * player_test.go
 *
 * Copyright 2023 Dariusz Sikora <ds@isangeles.dev>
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

package game

import (
	"testing"

	"github.com/isangeles/flame"
	"github.com/isangeles/flame/character"
	"github.com/isangeles/flame/data/res"
	"github.com/isangeles/flame/data/res/lang"
	"github.com/isangeles/flame/item"
)

// TestCharSetPosition tests setting position for the game character.
func TestCharSetPosition(t *testing.T) {
	// Create game.
	mod := flame.NewModule(res.ModuleData{})
	game := New(mod)
	// Create character.
	char := character.New(res.CharacterData{ID: "char", Level: 1})
	gameChar := NewPlayer(char, game)
	// Test.
	gameChar.SetPosition(10, 10)
	x, y := gameChar.Position()
	if x != 10 || y != 10 {
		t.Errorf("Character position invalid: %fx%f != 10x10",
			x, y)
	}
	x, y = gameChar.DestPoint()
	if x != 10 || y != 10 {
		t.Errorf("Character destination point invalid: %fx%f != 10x10",
			x, y)
	}
}

func TestEquipPreservesTranslatedError(t *testing.T) {
	previous := res.TranslationBases
	res.TranslationBases = []*res.TranslationBaseData{{ID: lang.ID}}
	t.Cleanup(func() { res.TranslationBases = previous })

	const message = "No valid slot (100%)"
	lang.AddTranslation(res.TranslationData{
		ID:    "equip_no_valid_slot_error",
		Texts: []string{message},
	})

	player := NewPlayer(character.New(res.CharacterData{ID: "char", Level: 1}), nil)
	armor := item.NewArmor(res.ArmorData{ID: "armor"})
	if err := player.Equip(armor); err == nil || err.Error() != message {
		t.Errorf("Equip() error = %v, want %q", err, message)
	}
}
