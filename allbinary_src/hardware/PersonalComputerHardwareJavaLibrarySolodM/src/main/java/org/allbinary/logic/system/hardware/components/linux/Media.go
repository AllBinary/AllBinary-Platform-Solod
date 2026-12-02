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
// jpackage org.allbinary.logic.system.hardware.components.linux
// jclass Media extends Object implements HardwareComponentInterface MediaInterface
// jfield Media data
var Media__sinit int64 = 0
func Media__clinit() int64 {
	if (Media__sinit != 0) {
		return 0
	}
	Media__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Media__initFields(this int64) int64 {
	return 0
	return 0
}
func Media__init_1(this int64, p_data int64) int64 {
	var l_data int64 = p_data
	_ = l_data
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Media__initFields(this)
	Media__uset_data(this, l_data)
	return 0
	return 0
}
func Media__new_1(p_data int64) int64 {
	Media__clinit()
	var this int64 = jnew(jcid_Media, jsize_Media)
	_ = this
	Media__init_1(this, p_data)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Media__m_compareTo_1__pO(this int64, p_componentInterface int64) int64 {
	var l_componentInterface int64 = p_componentInterface
	_ = l_componentInterface
	return 1
	return 0
	return 0
}
func Media__m_toString_0(this int64) int64 {
	return Media__uget_data(this)
	return 0
	return 0
}

