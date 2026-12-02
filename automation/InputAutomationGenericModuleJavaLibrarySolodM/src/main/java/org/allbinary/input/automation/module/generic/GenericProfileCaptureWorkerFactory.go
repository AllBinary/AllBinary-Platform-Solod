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
// jpackage org.allbinary.input.automation.module.generic
// jclass GenericProfileCaptureWorkerFactory extends Object
var GenericProfileCaptureWorkerFactory__sinit int64 = 0
func GenericProfileCaptureWorkerFactory__clinit() int64 {
	if (GenericProfileCaptureWorkerFactory__sinit != 0) {
		return 0
	}
	GenericProfileCaptureWorkerFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func GenericProfileCaptureWorkerFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileCaptureWorkerFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileCaptureWorkerFactory__initFields(this)
	return 0
	return 0
}
func GenericProfileCaptureWorkerFactory__new_0() int64 {
	GenericProfileCaptureWorkerFactory__clinit()
	var this int64 = jnew(jcid_GenericProfileCaptureWorkerFactory, jsize_GenericProfileCaptureWorkerFactory)
	_ = this
	GenericProfileCaptureWorkerFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileCaptureWorkerFactory__s_getInstance_1__pO(p_genericProfile int64) int64 {
	GenericProfileCaptureWorkerFactory__clinit()
	var l_genericProfile int64 = p_genericProfile
	_ = l_genericProfile
	var l_vector int64 = jm_getGenericProfileDataWorkerTypeVector_0(l_genericProfile)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68048 bool = true
		_ = jfirst_N68048
		for {
			if (!jfirst_N68048) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68048 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_genericProfileDataWorkerType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_genericProfileDataWorkerType
			if (jexc != 0) {
				break
			}
			if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_SCREEN_CAPTURE()))) {
				return ScreenCaptureImagesWorker__new_0()
			} else if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_SAVED_CAPTURE()))) {
				return SavedCaptureImagesWorker__new_1(l_genericProfileDataWorkerType)
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_literal(&jls_eca94f5444b2, "No CaptureWorkerInterface specified in GenericProfile")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_eca94f5444b2 int64 = 0

