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
// jclass Usb extends Object implements HardwareComponentInterface UsbInterface
// jfield Usb data
var Usb__sinit int64 = 0
func Usb__clinit() int64 {
	if (Usb__sinit != 0) {
		return 0
	}
	Usb__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Usb__initFields(this int64) int64 {
	return 0
	return 0
}
func Usb__init_1(this int64, p_data int64) int64 {
	var l_data int64 = p_data
	_ = l_data
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Usb__initFields(this)
	Usb__uset_data(this, l_data)
	return 0
	return 0
}
func Usb__new_1(p_data int64) int64 {
	Usb__clinit()
	var this int64 = jnew(jcid_Usb, jsize_Usb)
	_ = this
	Usb__init_1(this, p_data)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Usb__m_compareTo_1__pO(this int64, p_componentInterface int64) int64 {
	var l_componentInterface int64 = p_componentInterface
	_ = l_componentInterface
	return 1
	return 0
	return 0
}
func Usb__m_toString_0(this int64) int64 {
	return Usb__uget_data(this)
	return 0
	return 0
}

