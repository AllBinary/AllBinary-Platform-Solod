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
// jpackage org.allbinary.logic.system.os.android
// jclass AndroidOperatingSystemFactory extends Object
// jfield AndroidOperatingSystemFactory logUtil tsUtil
var AndroidOperatingSystemFactory__sinit int64 = 0
var AndroidOperatingSystemFactory__sv_instance int64 = 0
func AndroidOperatingSystemFactory__sget_instance() int64 {
	AndroidOperatingSystemFactory__clinit()
	return AndroidOperatingSystemFactory__sv_instance
	return 0
}
func AndroidOperatingSystemFactory__sset_instance(v int64) int64 {
	AndroidOperatingSystemFactory__clinit()
	AndroidOperatingSystemFactory__sv_instance = v
	return v
	return 0
}
func AndroidOperatingSystemFactory__clinit() int64 {
	if (AndroidOperatingSystemFactory__sinit != 0) {
		return 0
	}
	AndroidOperatingSystemFactory__sinit = 1
	Object__clinit()
	AndroidOperatingSystemFactory__sv_instance = AndroidOperatingSystemFactory__new_0()
	return 0
	return 0
}
func AndroidOperatingSystemFactory__initFields(this int64) int64 {
	AndroidOperatingSystemFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidOperatingSystemFactory__uset_tsUtil(this, TsUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidOperatingSystemFactory__s_getInstance_0() int64 {
	AndroidOperatingSystemFactory__clinit()
	return AndroidOperatingSystemFactory__sget_instance()
	return 0
	return 0
}
func AndroidOperatingSystemFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidOperatingSystemFactory__initFields(this)
	return 0
	return 0
}
func AndroidOperatingSystemFactory__new_0() int64 {
	AndroidOperatingSystemFactory__clinit()
	var this int64 = jnew(jcid_AndroidOperatingSystemFactory, jsize_AndroidOperatingSystemFactory)
	_ = this
	AndroidOperatingSystemFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidOperatingSystemFactory__m_getOperatingSystemInstance_0(this int64) int64 {
	for {
		var l_GenericOperatingSystem int64 = 0
		_ = l_GenericOperatingSystem
		var l_systemProperties int64 = SystemProperties__s_getInstance_0()
		_ = l_systemProperties
		if (jexc != 0) {
			break
		}
		var l_osName int64 = jm_getName_0(l_systemProperties)
		_ = l_osName
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_2__hSS(AndroidOperatingSystemFactory__uget_tsUtil(this), l_osName, jgetf_ANDROID(OperatingSystems__s_getInstance_0())) == 0))) {
			l_GenericOperatingSystem = AndroidOS__new_0()
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_isUnknownSpecificOSAllowed_0(OperatingSystems__s_getInstance_0())) {
				l_GenericOperatingSystem = AndroidOS__new_0()
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_97ffcb048dcd, "Specific Android OS Not Supported: "), l_osName)))
				if (jexc != 0) {
					break
				}
			}
		}
		return l_GenericOperatingSystem
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(AndroidOperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_465a34250f72, "Failed to get OperatingSystem returning NoOperatingSystem"), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
		return NoOperatingSystem__sget_NO_OPERATING_SYSTEM()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_97ffcb048dcd int64 = 0
var jls_465a34250f72 int64 = 0

