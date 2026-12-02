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
// jpackage org.allbinary.bundle.logic.preloader
// jclass AllBinaryPreloaderActivator extends Object implements BundleActivator
// jfield AllBinaryPreloaderActivator logUtil commonStrings
var AllBinaryPreloaderActivator__sinit int64 = 0
var AllBinaryPreloaderActivator__sv_context int64 = 0
func AllBinaryPreloaderActivator__sget_context() int64 {
	AllBinaryPreloaderActivator__clinit()
	return AllBinaryPreloaderActivator__sv_context
	return 0
}
func AllBinaryPreloaderActivator__sset_context(v int64) int64 {
	AllBinaryPreloaderActivator__clinit()
	AllBinaryPreloaderActivator__sv_context = v
	return v
	return 0
}
var AllBinaryPreloaderActivator__sv_CRYPT_REGISTRY_NAME int64 = 0
func AllBinaryPreloaderActivator__sget_CRYPT_REGISTRY_NAME() int64 {
	AllBinaryPreloaderActivator__clinit()
	return AllBinaryPreloaderActivator__sv_CRYPT_REGISTRY_NAME
	return 0
}
func AllBinaryPreloaderActivator__sset_CRYPT_REGISTRY_NAME(v int64) int64 {
	AllBinaryPreloaderActivator__clinit()
	AllBinaryPreloaderActivator__sv_CRYPT_REGISTRY_NAME = v
	return v
	return 0
}
func AllBinaryPreloaderActivator__clinit() int64 {
	if (AllBinaryPreloaderActivator__sinit != 0) {
		return 0
	}
	AllBinaryPreloaderActivator__sinit = 1
	Object__clinit()
	AllBinaryPreloaderActivator__sv_CRYPT_REGISTRY_NAME = jr_literal(&jls_d7da3d1b3453, "bundle.abcs.logic.system.loader.CryptService")
	return 0
	return 0
}
func AllBinaryPreloaderActivator__initFields(this int64) int64 {
	AllBinaryPreloaderActivator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AllBinaryPreloaderActivator__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryPreloaderActivator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AllBinaryPreloaderActivator__initFields(this)
	return 0
	return 0
}
func AllBinaryPreloaderActivator__new_0() int64 {
	AllBinaryPreloaderActivator__clinit()
	var this int64 = jnew(jcid_AllBinaryPreloaderActivator, jsize_AllBinaryPreloaderActivator)
	_ = this
	AllBinaryPreloaderActivator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllBinaryPreloaderActivator__s_getBundleContext_0() int64 {
	AllBinaryPreloaderActivator__clinit()
	return AllBinaryPreloaderActivator__sget_context()
	return 0
	return 0
}
func AllBinaryPreloaderActivator__m_start_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	for {
		jm_putF_3__hSOS(AllBinaryPreloaderActivator__uget_logUtil(this), jgetf_START(AllBinaryPreloaderActivator__uget_commonStrings(this)), this, jr_literal(&jls_95156539e839, "start"))
		if (jexc != 0) {
			break
		}
		AllBinaryPreloaderActivator__sset_context(l_context)
		jm_registerAsService_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AllBinaryPreloaderActivator__uget_logUtil(this), jgetf_EXCEPTION(AllBinaryPreloaderActivator__uget_commonStrings(this)), this, jr_literal(&jls_95156539e839, "start"), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryPreloaderActivator__m_registerAsService_0(this int64) int64 {
	var l_properties int64 = jm_createHashtable_0(StdUtil__s_getInstance_0())
	_ = l_properties
	if (jexc != 0) {
		return 0
	}
	var l_serviceRegistration int64 = jm_registerService_3__hSOO(AllBinaryPreloaderActivator__sget_context(), AllBinaryPreloaderActivator__uget_CRYPT_REGISTRY_NAME(this), CryptServiceFactory__new_0(), l_properties)
	_ = l_serviceRegistration
	if (jexc != 0) {
		return 0
	}
	var l_serviceReference int64 = jm_getReference_0(l_serviceRegistration)
	_ = l_serviceReference
	if (jexc != 0) {
		return 0
	}
	l_serviceReference = jm_getServiceReference_1__hS(AllBinaryPreloaderActivator__sget_context(), AllBinaryPreloaderActivator__uget_CRYPT_REGISTRY_NAME(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_serviceReference == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_20d3f5b0cdc9, "No Such Service Reference")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AllBinaryPreloaderActivator__m_stop_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(AllBinaryPreloaderActivator__uget_logUtil(this), jgetf_START(AllBinaryPreloaderActivator__uget_commonStrings(this)), this, jr_literal(&jls_bd87fd30e3ab, "stop"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_d7da3d1b3453 int64 = 0
var jls_95156539e839 int64 = 0
var jls_20d3f5b0cdc9 int64 = 0
var jls_bd87fd30e3ab int64 = 0

