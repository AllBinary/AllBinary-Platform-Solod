//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2019 AllBinary 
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
// jpackage org.allbinary.android
// jclass AndroidServicesUtil extends Object
// jfield AndroidServicesUtil logUtil resourceUtil SERVICE_LIMIT_MAX IS_SERVICE_RUNNING SERVICE_NOT_FOUND_RUNNING
var AndroidServicesUtil__sinit int64 = 0
var AndroidServicesUtil__sv_instance int64 = 0
func AndroidServicesUtil__sget_instance() int64 {
	AndroidServicesUtil__clinit()
	return AndroidServicesUtil__sv_instance
	return 0
}
func AndroidServicesUtil__sset_instance(v int64) int64 {
	AndroidServicesUtil__clinit()
	AndroidServicesUtil__sv_instance = v
	return v
	return 0
}
func AndroidServicesUtil__clinit() int64 {
	if (AndroidServicesUtil__sinit != 0) {
		return 0
	}
	AndroidServicesUtil__sinit = 1
	Object__clinit()
	AndroidServicesUtil__sv_instance = AndroidServicesUtil__new_0()
	return 0
	return 0
}
func AndroidServicesUtil__initFields(this int64) int64 {
	AndroidServicesUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidServicesUtil__uset_resourceUtil(this, ResourceUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidServicesUtil__uset_SERVICE_LIMIT_MAX(this, 1000)
	if (jexc != 0) {
		return 0
	}
	AndroidServicesUtil__uset_IS_SERVICE_RUNNING(this, jr_literal(&jls_c3ea81a6ed42, "isServiceRunning"))
	if (jexc != 0) {
		return 0
	}
	AndroidServicesUtil__uset_SERVICE_NOT_FOUND_RUNNING(this, jr_literal(&jls_4d1896d263d4, "Service not found Running: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidServicesUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AndroidServicesUtil__initFields(this)
	return 0
}
func AndroidServicesUtil__new_0() int64 {
	AndroidServicesUtil__clinit()
	var this int64 = jnew(jcid_AndroidServicesUtil, jsize_AndroidServicesUtil)
	_ = this
	AndroidServicesUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidServicesUtil__s_getInstance_0() int64 {
	AndroidServicesUtil__clinit()
	return AndroidServicesUtil__sget_instance()
	return 0
	return 0
}
func AndroidServicesUtil__m_isServiceRunning_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_activityManager int64 = jm_getSystemService_1__hU(jm_getContext_0(AndroidServicesUtil__uget_resourceUtil(this)), Context__sget_ACTIVITY_SERVICE())
	_ = l_activityManager
	if (jexc != 0) {
		return 0
	}
	var l_runningServicesList int64 = jm_getRunningServices_1__hI(l_activityManager, AndroidServicesUtil__uget_SERVICE_LIMIT_MAX(this))
	_ = l_runningServicesList
	if (jexc != 0) {
		return 0
	}
	var l_runningServiceInfo int64 = 0
	_ = l_runningServiceInfo
	var l_serviceComponent int64 = 0
	_ = l_serviceComponent
	var l_serviceName int64 = 0
	_ = l_serviceName
	var l_size int64 = jm_size_0(l_runningServicesList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77343 bool = true
		_ = jfirst_N77343
		for {
			if (!jfirst_N77343) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77343 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_runningServiceInfo = jm_get_1__hI(l_runningServicesList, l_index)
			if (jexc != 0) {
				break
			}
			l_serviceComponent = jgetf_service(l_runningServiceInfo)
			l_serviceName = jm_toString_0(l_serviceComponent)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_indexOf_1__hS(l_serviceName, l_name) >= 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(AndroidServicesUtil__uget_logUtil(this), jr_concat(AndroidServicesUtil__uget_SERVICE_NOT_FOUND_RUNNING(this), l_name), this, AndroidServicesUtil__uget_IS_SERVICE_RUNNING(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
var jls_c3ea81a6ed42 int64 = 0
var jls_4d1896d263d4 int64 = 0

