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
// jpackage org.allbinary.input.automation.actions.script.condition.processors
// jclass BasicProfileActionScriptProcessor extends ProfileActionScriptItem implements ProfileActionScriptProcessorInterface
var BasicProfileActionScriptProcessor__sinit int64 = 0
func BasicProfileActionScriptProcessor__clinit() int64 {
	if (BasicProfileActionScriptProcessor__sinit != 0) {
		return 0
	}
	BasicProfileActionScriptProcessor__sinit = 1
	ProfileActionScriptItem__clinit()
	return 0
	return 0
}
func BasicProfileActionScriptProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicProfileActionScriptProcessor__init_2(this int64, p_label int64, p_node int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	var l_node int64 = p_node
	_ = l_node
	ProfileActionScriptItem__init_2(this, l_label, l_node)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptProcessor__initFields(this)
	return 0
	return 0
}
func BasicProfileActionScriptProcessor__new_2(p_label int64, p_node int64) int64 {
	BasicProfileActionScriptProcessor__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptProcessor, jsize_BasicProfileActionScriptProcessor)
	_ = this
	BasicProfileActionScriptProcessor__init_2(this, p_label, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptProcessor__init_1(this int64, p_label int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	ProfileActionScriptItem__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptProcessor__initFields(this)
	return 0
	return 0
}
func BasicProfileActionScriptProcessor__new_1(p_label int64) int64 {
	BasicProfileActionScriptProcessor__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptProcessor, jsize_BasicProfileActionScriptProcessor)
	_ = this
	BasicProfileActionScriptProcessor__init_1(this, p_label)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptProcessor__m_actionPerformed_1__pO(this int64, p_actionEvent int64) int64 {
	var l_actionEvent int64 = p_actionEvent
	_ = l_actionEvent
	ProfileActionScriptItem__m_actionPerformed_1__hO(this, l_actionEvent)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_compareTo_1__hU(jm_getActionCommand_0(l_actionEvent), BasicProfileActionScriptProcessor__uget_DELETE(this)) == 0))) {
		if jt(jb(jisa(jclass(jm_getParent_0(this)), jcid_ProfileActionScriptConditionInterface))) {
			var l_profileActionScriptConditionInterface int64 = jm_getParent_0(this)
			_ = l_profileActionScriptConditionInterface
			if (jexc != 0) {
				return 0
			}
			jm_removeProcessor_1__hO(l_profileActionScriptConditionInterface, this)
			if (jexc != 0) {
				return 0
			}
			jm_updateJTree_0(jm_getJTreeInterface_0(JTreeInterfaceFactory__s_getInstance_0()))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func BasicProfileActionScriptProcessor__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfileActionScriptProcessorData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

