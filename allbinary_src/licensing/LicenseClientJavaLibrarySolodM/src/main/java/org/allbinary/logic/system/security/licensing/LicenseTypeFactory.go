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
// jpackage org.allbinary.logic.system.security.licensing
// jclass LicenseTypeFactory extends Object
// jfield LicenseTypeFactory UNKNOWN DEMO NORMAL
var LicenseTypeFactory__sinit int64 = 0
var LicenseTypeFactory__sv_instance int64 = 0
func LicenseTypeFactory__sget_instance() int64 {
	LicenseTypeFactory__clinit()
	return LicenseTypeFactory__sv_instance
	return 0
}
func LicenseTypeFactory__sset_instance(v int64) int64 {
	LicenseTypeFactory__clinit()
	LicenseTypeFactory__sv_instance = v
	return v
	return 0
}
func LicenseTypeFactory__clinit() int64 {
	if (LicenseTypeFactory__sinit != 0) {
		return 0
	}
	LicenseTypeFactory__sinit = 1
	Object__clinit()
	LicenseTypeFactory__sv_instance = LicenseTypeFactory__new_0()
	return 0
	return 0
}
func LicenseTypeFactory__initFields(this int64) int64 {
	LicenseTypeFactory__uset_UNKNOWN(this, LicenseType__new_1(jgetf_UNKNOWN(CommonStrings__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	LicenseTypeFactory__uset_DEMO(this, LicenseType__new_1(jr_literal(&jls_fcb6b0992c05, "Demo")))
	if (jexc != 0) {
		return 0
	}
	LicenseTypeFactory__uset_NORMAL(this, LicenseType__new_1(jr_literal(&jls_095bdb44663e, "Normal")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return LicenseTypeFactory__initFields(this)
	return 0
}
func LicenseTypeFactory__new_0() int64 {
	LicenseTypeFactory__clinit()
	var this int64 = jnew(jcid_LicenseTypeFactory, jsize_LicenseTypeFactory)
	_ = this
	LicenseTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LicenseTypeFactory__s_getInstance_0() int64 {
	LicenseTypeFactory__clinit()
	return LicenseTypeFactory__sget_instance()
	return 0
	return 0
}
func LicenseTypeFactory__m_getInstance_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	if jt(jb((jm_compareTo_1__hS(jm_getName_0(LicenseTypeFactory__uget_DEMO(this)), l_name) == 0))) {
		return LicenseTypeFactory__uget_DEMO(this)
	} else if jt(jb((jm_compareTo_1__hS(jm_getName_0(LicenseTypeFactory__uget_NORMAL(this)), l_name) == 0))) {
		return LicenseTypeFactory__uget_NORMAL(this)
	}
	return LicenseTypeFactory__uget_UNKNOWN(this)
	return 0
	return 0
}
var jls_fcb6b0992c05 int64 = 0
var jls_095bdb44663e int64 = 0

