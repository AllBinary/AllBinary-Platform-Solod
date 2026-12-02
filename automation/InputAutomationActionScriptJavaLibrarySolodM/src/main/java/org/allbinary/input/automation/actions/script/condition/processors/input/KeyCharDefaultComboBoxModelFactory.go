//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass KeyCharDefaultComboBoxModelFactory extends Object
var KeyCharDefaultComboBoxModelFactory__sinit int64 = 0
func KeyCharDefaultComboBoxModelFactory__clinit() int64 {
	if (KeyCharDefaultComboBoxModelFactory__sinit != 0) {
		return 0
	}
	KeyCharDefaultComboBoxModelFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func KeyCharDefaultComboBoxModelFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyCharDefaultComboBoxModelFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyCharDefaultComboBoxModelFactory__initFields(this)
	return 0
	return 0
}
func KeyCharDefaultComboBoxModelFactory__new_0() int64 {
	KeyCharDefaultComboBoxModelFactory__clinit()
	var this int64 = jnew(jcid_KeyCharDefaultComboBoxModelFactory, jsize_KeyCharDefaultComboBoxModelFactory)
	_ = this
	KeyCharDefaultComboBoxModelFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyCharDefaultComboBoxModelFactory__s_getInstance_0() int64 {
	KeyCharDefaultComboBoxModelFactory__clinit()
	var l_defaultComboBoxModel int64 = DefaultComboBoxModel__new_0()
	_ = l_defaultComboBoxModel
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = KeySingletonFactory__s_getArray_0()
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N66921 bool = true
		_ = jfirst_N66921
		for {
			if (!jfirst_N66921) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66921 = false
			if (!jt(jb((l_index < jr_alen(l_keyArray))))) {
				break
			}
			var l_nextKey int64 = jr_aget(l_keyArray, l_index)
			_ = l_nextKey
			if (jexc != 0) {
				break
			}
			var l_keyStroke int64 = KeyStroke__s_getKeyStroke_2__hII(jm_intValue_0(l_nextKey), 0)
			_ = l_keyStroke
			if (jexc != 0) {
				break
			}
			var l_keyChar int64 = KeyStrokeMap__s_getChar_1__hO(l_keyStroke)
			_ = l_keyChar
			if (jexc != 0) {
				break
			}
			jm_addElement_1__hS(l_defaultComboBoxModel, jr_strOfChar(l_keyChar))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_defaultComboBoxModel
	return 0
	return 0
}

