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
// jclass KeyNameDefaultComboBoxModelFactory extends Object
var KeyNameDefaultComboBoxModelFactory__sinit int64 = 0
func KeyNameDefaultComboBoxModelFactory__clinit() int64 {
	if (KeyNameDefaultComboBoxModelFactory__sinit != 0) {
		return 0
	}
	KeyNameDefaultComboBoxModelFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func KeyNameDefaultComboBoxModelFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyNameDefaultComboBoxModelFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyNameDefaultComboBoxModelFactory__initFields(this)
	return 0
	return 0
}
func KeyNameDefaultComboBoxModelFactory__new_0() int64 {
	KeyNameDefaultComboBoxModelFactory__clinit()
	var this int64 = jnew(jcid_KeyNameDefaultComboBoxModelFactory, jsize_KeyNameDefaultComboBoxModelFactory)
	_ = this
	KeyNameDefaultComboBoxModelFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyNameDefaultComboBoxModelFactory__s_getInstance_0() int64 {
	KeyNameDefaultComboBoxModelFactory__clinit()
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
		var jfirst_N66702 bool = true
		_ = jfirst_N66702
		for {
			if (!jfirst_N66702) {
				l_index = ji((l_index + 1))
			}
			jfirst_N66702 = false
			if (!jt(jb((l_index < jr_alen(l_keyArray))))) {
				break
			}
			var l_keyAsString int64 = AwtKeyEvent__s_getKeyText_1__hO(jr_aget(l_keyArray, l_index))
			_ = l_keyAsString
			if (jexc != 0) {
				break
			}
			jm_addElement_1__hS(l_defaultComboBoxModel, l_keyAsString)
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

