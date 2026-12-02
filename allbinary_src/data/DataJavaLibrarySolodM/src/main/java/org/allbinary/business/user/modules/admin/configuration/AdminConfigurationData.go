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
// jpackage org.allbinary.business.user.modules.admin.configuration
// jclass AdminConfigurationData extends Object
var AdminConfigurationData__sinit int64 = 0
var AdminConfigurationData__sv_CONTEXTNAME int64 = 0
func AdminConfigurationData__sget_CONTEXTNAME() int64 {
	AdminConfigurationData__clinit()
	return AdminConfigurationData__sv_CONTEXTNAME
	return 0
}
func AdminConfigurationData__sset_CONTEXTNAME(v int64) int64 {
	AdminConfigurationData__clinit()
	AdminConfigurationData__sv_CONTEXTNAME = v
	return v
	return 0
}
func AdminConfigurationData__clinit() int64 {
	if (AdminConfigurationData__sinit != 0) {
		return 0
	}
	AdminConfigurationData__sinit = 1
	Object__clinit()
	AdminConfigurationData__sv_CONTEXTNAME = jr_literal(&jls_13045abc02e4, "Admin")
	return 0
	return 0
}
func AdminConfigurationData__initFields(this int64) int64 {
	return 0
	return 0
}
func AdminConfigurationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AdminConfigurationData__initFields(this)
	return 0
}
func AdminConfigurationData__new_0() int64 {
	AdminConfigurationData__clinit()
	var this int64 = jnew(jcid_AdminConfigurationData, jsize_AdminConfigurationData)
	_ = this
	AdminConfigurationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_13045abc02e4 int64 = 0

