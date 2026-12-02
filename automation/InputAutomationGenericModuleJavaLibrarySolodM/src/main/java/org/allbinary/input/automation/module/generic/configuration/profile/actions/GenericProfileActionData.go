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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions
// jclass GenericProfileActionData extends Object
var GenericProfileActionData__sinit int64 = 0
var GenericProfileActionData__sv_NAME int64 = 0
func GenericProfileActionData__sget_NAME() int64 {
	GenericProfileActionData__clinit()
	return GenericProfileActionData__sv_NAME
	return 0
}
func GenericProfileActionData__sset_NAME(v int64) int64 {
	GenericProfileActionData__clinit()
	GenericProfileActionData__sv_NAME = v
	return v
	return 0
}
var GenericProfileActionData__sv_SCRIPT int64 = 0
func GenericProfileActionData__sget_SCRIPT() int64 {
	GenericProfileActionData__clinit()
	return GenericProfileActionData__sv_SCRIPT
	return 0
}
func GenericProfileActionData__sset_SCRIPT(v int64) int64 {
	GenericProfileActionData__clinit()
	GenericProfileActionData__sv_SCRIPT = v
	return v
	return 0
}
func GenericProfileActionData__clinit() int64 {
	if (GenericProfileActionData__sinit != 0) {
		return 0
	}
	GenericProfileActionData__sinit = 1
	Object__clinit()
	GenericProfileActionData__sv_NAME = jr_literal(&jls_6d4e5868bd93, "GENERIC_CONFIGURATION_PROFILE_ACTION_NAME")
	GenericProfileActionData__sv_SCRIPT = jr_literal(&jls_84d0b6697a53, "GENERIC_CONFIGURATION_PROFILE_ACTION_SCRIPT")
	return 0
	return 0
}
func GenericProfileActionData__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionData__initFields(this)
	return 0
	return 0
}
func GenericProfileActionData__new_0() int64 {
	GenericProfileActionData__clinit()
	var this int64 = jnew(jcid_GenericProfileActionData, jsize_GenericProfileActionData)
	_ = this
	GenericProfileActionData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_6d4e5868bd93 int64 = 0
var jls_84d0b6697a53 int64 = 0

