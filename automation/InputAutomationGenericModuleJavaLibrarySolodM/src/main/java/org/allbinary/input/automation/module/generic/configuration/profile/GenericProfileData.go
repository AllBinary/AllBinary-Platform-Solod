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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile
// jclass GenericProfileData extends Object
var GenericProfileData__sinit int64 = 0
var GenericProfileData__sv_NAME int64 = 0
func GenericProfileData__sget_NAME() int64 {
	GenericProfileData__clinit()
	return GenericProfileData__sv_NAME
	return 0
}
func GenericProfileData__sset_NAME(v int64) int64 {
	GenericProfileData__clinit()
	GenericProfileData__sv_NAME = v
	return v
	return 0
}
func GenericProfileData__clinit() int64 {
	if (GenericProfileData__sinit != 0) {
		return 0
	}
	GenericProfileData__sinit = 1
	Object__clinit()
	GenericProfileData__sv_NAME = jr_literal(&jls_90ab3a62f9ba, "GENERIC_PROFILE_NAME")
	return 0
	return 0
}
func GenericProfileData__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileData__initFields(this)
	return 0
	return 0
}
func GenericProfileData__new_0() int64 {
	GenericProfileData__clinit()
	var this int64 = jnew(jcid_GenericProfileData, jsize_GenericProfileData)
	_ = this
	GenericProfileData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_90ab3a62f9ba int64 = 0

