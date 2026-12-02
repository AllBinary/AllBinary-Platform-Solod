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
// jpackage org.allbinary.logic.system.os
// jclass OperatingSystemFactory extends Object
// jfield OperatingSystemFactory logUtil genericOperatingSystem hasDetected
var OperatingSystemFactory__sinit int64 = 0
var OperatingSystemFactory__sv_instance int64 = 0
func OperatingSystemFactory__sget_instance() int64 {
	OperatingSystemFactory__clinit()
	return OperatingSystemFactory__sv_instance
	return 0
}
func OperatingSystemFactory__sset_instance(v int64) int64 {
	OperatingSystemFactory__clinit()
	OperatingSystemFactory__sv_instance = v
	return v
	return 0
}
func OperatingSystemFactory__clinit() int64 {
	if (OperatingSystemFactory__sinit != 0) {
		return 0
	}
	OperatingSystemFactory__sinit = 1
	Object__clinit()
	OperatingSystemFactory__sv_instance = OperatingSystemFactory__new_0()
	return 0
	return 0
}
func OperatingSystemFactory__initFields(this int64) int64 {
	OperatingSystemFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OperatingSystemFactory__uset_genericOperatingSystem(this, NoOperatingSystem__sget_NO_OPERATING_SYSTEM())
	if (jexc != 0) {
		return 0
	}
	OperatingSystemFactory__uset_hasDetected(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OperatingSystemFactory__s_getInstance_0() int64 {
	OperatingSystemFactory__clinit()
	return OperatingSystemFactory__sget_instance()
	return 0
	return 0
}
func OperatingSystemFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OperatingSystemFactory__initFields(this)
	return 0
	return 0
}
func OperatingSystemFactory__new_0() int64 {
	OperatingSystemFactory__clinit()
	var this int64 = jnew(jcid_OperatingSystemFactory, jsize_OperatingSystemFactory)
	_ = this
	OperatingSystemFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OperatingSystemFactory__m_getOperatingSystemInstance_0(this int64) int64 {
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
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
		if jt(jnot(OperatingSystemFactory__uget_hasDetected(this))) {
			OperatingSystemFactory__uset_hasDetected(this, 1)
			if jt(jb((jm_indexOf_1__hS(l_osName, jgetf_ANDROID(OperatingSystems__s_getInstance_0())) >= 0))) {
				jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_abfe4a37bf48, "Found a Android OS"), this, jgetf_GET_INSTANCE(l_commonStrings))
				if (jexc != 0) {
					break
				}
				OperatingSystemFactory__uset_genericOperatingSystem(this, jm_getOperatingSystemInstance_0(AndroidOperatingSystemFactory__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_f04e429c5ac9, "Operating System Info: ")), jm_toString_0(OperatingSystemFactory__uget_genericOperatingSystem(this)))), this, jgetf_GET_INSTANCE(l_commonStrings))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_indexOf_1__hS(l_osName, jgetf_HARMONY(OperatingSystems__s_getInstance_0())) >= 0))) {
				jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jr_literal(&jls_9c4ce6fef828, "Found a Harmony OS"), this, jgetf_GET_INSTANCE(l_commonStrings))
				if (jexc != 0) {
					break
				}
				OperatingSystemFactory__uset_genericOperatingSystem(this, jm_getOperatingSystemInstance_0(AndroidOperatingSystemFactory__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(OperatingSystemFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_f04e429c5ac9, "Operating System Info: ")), jm_toString_0(OperatingSystemFactory__uget_genericOperatingSystem(this)))), this, jgetf_GET_INSTANCE(l_commonStrings))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_df58fbd76d7d, "OS Not Supported: ")), l_osName))))
				if (jexc != 0) {
					break
				}
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		OperatingSystemFactory__uset_genericOperatingSystem(this, NoOperatingSystem__sget_NO_OPERATING_SYSTEM())
		jm_put_4__hSOSU(OperatingSystemFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return OperatingSystemFactory__uget_genericOperatingSystem(this)
	return 0
	return 0
}
var jls_abfe4a37bf48 int64 = 0
var jls_f04e429c5ac9 int64 = 0
var jls_9c4ce6fef828 int64 = 0
var jls_df58fbd76d7d int64 = 0

