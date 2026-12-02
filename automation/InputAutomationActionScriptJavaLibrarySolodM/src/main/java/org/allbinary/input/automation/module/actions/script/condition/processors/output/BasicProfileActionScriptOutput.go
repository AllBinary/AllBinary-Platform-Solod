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
// jpackage org.allbinary.input.automation.module.actions.script.condition.processors.output
// jclass BasicProfileActionScriptOutput extends BasicProfileActionScriptProcessor implements ProfileActionScriptOutputInterface
var BasicProfileActionScriptOutput__sinit int64 = 0
func BasicProfileActionScriptOutput__clinit() int64 {
	if (BasicProfileActionScriptOutput__sinit != 0) {
		return 0
	}
	BasicProfileActionScriptOutput__sinit = 1
	BasicProfileActionScriptProcessor__clinit()
	return 0
	return 0
}
func BasicProfileActionScriptOutput__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicProfileActionScriptOutput__init_2(this int64, p_label int64, p_node int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	var l_node int64 = p_node
	_ = l_node
	BasicProfileActionScriptProcessor__init_2(this, l_label, l_node)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptOutput__initFields(this)
	return 0
	return 0
}
func BasicProfileActionScriptOutput__new_2(p_label int64, p_node int64) int64 {
	BasicProfileActionScriptOutput__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptOutput, jsize_BasicProfileActionScriptOutput)
	_ = this
	BasicProfileActionScriptOutput__init_2(this, p_label, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptOutput__init_1(this int64, p_label int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	BasicProfileActionScriptProcessor__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	BasicProfileActionScriptOutput__initFields(this)
	return 0
	return 0
}
func BasicProfileActionScriptOutput__new_1(p_label int64) int64 {
	BasicProfileActionScriptOutput__clinit()
	var this int64 = jnew(jcid_BasicProfileActionScriptOutput, jsize_BasicProfileActionScriptOutput)
	_ = this
	BasicProfileActionScriptOutput__init_1(this, p_label)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicProfileActionScriptOutput__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfileActionScriptOutputData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

