//
// * 
// * To change this license header, choose License Headers in Project Properties. 
// * To change this template file, choose Tools | Templates 
// * and open the template in the editor.  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.input.automation.actions.script
// jclass JTreeInterfaceFactory extends Object
// jfield JTreeInterfaceFactory jTreeInterface
var JTreeInterfaceFactory__sinit int64 = 0
var JTreeInterfaceFactory__sv_instance int64 = 0
func JTreeInterfaceFactory__sget_instance() int64 {
	JTreeInterfaceFactory__clinit()
	return JTreeInterfaceFactory__sv_instance
	return 0
}
func JTreeInterfaceFactory__sset_instance(v int64) int64 {
	JTreeInterfaceFactory__clinit()
	JTreeInterfaceFactory__sv_instance = v
	return v
	return 0
}
func JTreeInterfaceFactory__clinit() int64 {
	if (JTreeInterfaceFactory__sinit != 0) {
		return 0
	}
	JTreeInterfaceFactory__sinit = 1
	Object__clinit()
	JTreeInterfaceFactory__sv_instance = JTreeInterfaceFactory__new_0()
	return 0
	return 0
}
func JTreeInterfaceFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func JTreeInterfaceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return JTreeInterfaceFactory__initFields(this)
	return 0
}
func JTreeInterfaceFactory__new_0() int64 {
	JTreeInterfaceFactory__clinit()
	var this int64 = jnew(jcid_JTreeInterfaceFactory, jsize_JTreeInterfaceFactory)
	_ = this
	JTreeInterfaceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func JTreeInterfaceFactory__s_getInstance_0() int64 {
	JTreeInterfaceFactory__clinit()
	return JTreeInterfaceFactory__sget_instance()
	return 0
	return 0
}
func JTreeInterfaceFactory__m_set_1__pO(this int64, p_jTreeInterface int64) int64 {
	var l_jTreeInterface int64 = p_jTreeInterface
	_ = l_jTreeInterface
	JTreeInterfaceFactory__uset_jTreeInterface(this, l_jTreeInterface)
	return 0
	return 0
}
func JTreeInterfaceFactory__m_getJTreeInterface_0(this int64) int64 {
	return JTreeInterfaceFactory__uget_jTreeInterface(this)
	return 0
	return 0
}

