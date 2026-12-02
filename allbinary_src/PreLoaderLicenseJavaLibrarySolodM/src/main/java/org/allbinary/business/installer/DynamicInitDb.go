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
// jpackage org.allbinary.business.installer
// jclass DynamicInitDb extends InitDb
var DynamicInitDb__sinit int64 = 0
func DynamicInitDb__clinit() int64 {
	if (DynamicInitDb__sinit != 0) {
		return 0
	}
	DynamicInitDb__sinit = 1
	InitDb__clinit()
	return 0
	return 0
}
func DynamicInitDb__initFields(this int64) int64 {
	return 0
	return 0
}
func DynamicInitDb__init_1(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	InitDb__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DynamicInitDb__initFields(this)
	jm_setHelper_1__hU(this, InitDbHelperFactory__s_getInstance_1__hO(l_abeClientInformation))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DynamicInitDb__new_1(p_abeClientInformation int64) int64 {
	DynamicInitDb__clinit()
	var this int64 = jnew(jcid_DynamicInitDb, jsize_DynamicInitDb)
	_ = this
	DynamicInitDb__init_1(this, p_abeClientInformation)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DynamicInitDb__init_2(this int64, p_abeClientInformation int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	InitDb__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DynamicInitDb__initFields(this)
	jm_setHelper_1__hU(this, InitDbHelperFactory__s_getInstance_2__hOO(l_abeClientInformation, l_databaseConnectionInfoInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DynamicInitDb__new_2(p_abeClientInformation int64, p_databaseConnectionInfoInterface int64) int64 {
	DynamicInitDb__clinit()
	var this int64 = jnew(jcid_DynamicInitDb, jsize_DynamicInitDb)
	_ = this
	DynamicInitDb__init_2(this, p_abeClientInformation, p_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

