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
// jclass InputAutomationTypeDefaultComboBoxModelFactory extends Object
var InputAutomationTypeDefaultComboBoxModelFactory__sinit int64 = 0
func InputAutomationTypeDefaultComboBoxModelFactory__clinit() int64 {
	if (InputAutomationTypeDefaultComboBoxModelFactory__sinit != 0) {
		return 0
	}
	InputAutomationTypeDefaultComboBoxModelFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationTypeDefaultComboBoxModelFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationTypeDefaultComboBoxModelFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationTypeDefaultComboBoxModelFactory__initFields(this)
	return 0
	return 0
}
func InputAutomationTypeDefaultComboBoxModelFactory__new_0() int64 {
	InputAutomationTypeDefaultComboBoxModelFactory__clinit()
	var this int64 = jnew(jcid_InputAutomationTypeDefaultComboBoxModelFactory, jsize_InputAutomationTypeDefaultComboBoxModelFactory)
	_ = this
	InputAutomationTypeDefaultComboBoxModelFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationTypeDefaultComboBoxModelFactory__s_getInstance_0() int64 {
	InputAutomationTypeDefaultComboBoxModelFactory__clinit()
	var l_defaultComboBoxModel int64 = DefaultComboBoxModel__new_0()
	_ = l_defaultComboBoxModel
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(jm_get_0(InputRobotFactory__s_getInstance_0()))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_set)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_nameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67200 bool = true
		_ = jfirst_N67200
		for {
			if (!jfirst_N67200) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67200 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_addElement_1__hO(l_defaultComboBoxModel, jr_aget(l_nameArray, l_index))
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

