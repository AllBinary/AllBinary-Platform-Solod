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
// jclass GenericProfileDataWorkerData extends Object
var GenericProfileDataWorkerData__sinit int64 = 0
var GenericProfileDataWorkerData__sv_NAME int64 = 0
func GenericProfileDataWorkerData__sget_NAME() int64 {
	GenericProfileDataWorkerData__clinit()
	return GenericProfileDataWorkerData__sv_NAME
	return 0
}
func GenericProfileDataWorkerData__sset_NAME(v int64) int64 {
	GenericProfileDataWorkerData__clinit()
	GenericProfileDataWorkerData__sv_NAME = v
	return v
	return 0
}
func GenericProfileDataWorkerData__clinit() int64 {
	if (GenericProfileDataWorkerData__sinit != 0) {
		return 0
	}
	GenericProfileDataWorkerData__sinit = 1
	Object__clinit()
	GenericProfileDataWorkerData__sv_NAME = jr_literal(&jls_6a873d34d97d, "GENERIC_PROFILE_DATA_WORKER_NAME")
	return 0
	return 0
}
func GenericProfileDataWorkerData__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileDataWorkerData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileDataWorkerData__initFields(this)
	return 0
	return 0
}
func GenericProfileDataWorkerData__new_0() int64 {
	GenericProfileDataWorkerData__clinit()
	var this int64 = jnew(jcid_GenericProfileDataWorkerData, jsize_GenericProfileDataWorkerData)
	_ = this
	GenericProfileDataWorkerData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_6a873d34d97d int64 = 0

