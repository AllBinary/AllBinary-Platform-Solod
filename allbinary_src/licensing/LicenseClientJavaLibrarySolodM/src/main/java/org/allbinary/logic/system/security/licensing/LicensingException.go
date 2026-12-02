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
// jpackage org.allbinary.logic.system.security.licensing
// jclass LicensingException extends Exception
var LicensingException__sinit int64 = 0
var LicensingException__sv_serialVersionUID int64 = 0
func LicensingException__sget_serialVersionUID() int64 {
	LicensingException__clinit()
	return LicensingException__sv_serialVersionUID
	return 0
}
func LicensingException__sset_serialVersionUID(v int64) int64 {
	LicensingException__clinit()
	LicensingException__sv_serialVersionUID = v
	return v
	return 0
}
func LicensingException__clinit() int64 {
	if (LicensingException__sinit != 0) {
		return 0
	}
	LicensingException__sinit = 1
	Exception__clinit()
	LicensingException__sv_serialVersionUID = 1
	return 0
	return 0
}
func LicensingException__initFields(this int64) int64 {
	return 0
	return 0
}
func LicensingException__init_0(this int64) int64 {
	Exception__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LicensingException__initFields(this)
	return 0
	return 0
}
func LicensingException__new_0() int64 {
	LicensingException__clinit()
	var this int64 = jnew(jcid_LicensingException, jsize_LicensingException)
	_ = this
	LicensingException__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LicensingException__init_1(this int64, p_msg int64) int64 {
	var l_msg int64 = p_msg
	_ = l_msg
	Exception__init_1(this, l_msg)
	if (jexc != 0) {
		return 0
	}
	LicensingException__initFields(this)
	return 0
	return 0
}
func LicensingException__new_1(p_msg int64) int64 {
	LicensingException__clinit()
	var this int64 = jnew(jcid_LicensingException, jsize_LicensingException)
	_ = this
	LicensingException__init_1(this, p_msg)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

