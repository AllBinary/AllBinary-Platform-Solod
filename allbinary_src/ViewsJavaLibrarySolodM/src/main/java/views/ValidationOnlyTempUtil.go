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
// jpackage views
// jclass ValidationOnlyTempUtil extends Object
// jfield ValidationOnlyTempUtil logUtil
var ValidationOnlyTempUtil__sinit int64 = 0
var ValidationOnlyTempUtil__sv_instance int64 = 0
func ValidationOnlyTempUtil__sget_instance() int64 {
	ValidationOnlyTempUtil__clinit()
	return ValidationOnlyTempUtil__sv_instance
	return 0
}
func ValidationOnlyTempUtil__sset_instance(v int64) int64 {
	ValidationOnlyTempUtil__clinit()
	ValidationOnlyTempUtil__sv_instance = v
	return v
	return 0
}
func ValidationOnlyTempUtil__clinit() int64 {
	if (ValidationOnlyTempUtil__sinit != 0) {
		return 0
	}
	ValidationOnlyTempUtil__sinit = 1
	Object__clinit()
	ValidationOnlyTempUtil__sv_instance = ValidationOnlyTempUtil__new_0()
	return 0
	return 0
}
func ValidationOnlyTempUtil__initFields(this int64) int64 {
	ValidationOnlyTempUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationOnlyTempUtil__s_getInstance_0() int64 {
	ValidationOnlyTempUtil__clinit()
	return ValidationOnlyTempUtil__sget_instance()
	return 0
	return 0
}
func ValidationOnlyTempUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ValidationOnlyTempUtil__initFields(this)
	return 0
	return 0
}
func ValidationOnlyTempUtil__new_0() int64 {
	ValidationOnlyTempUtil__clinit()
	var this int64 = jnew(jcid_ValidationOnlyTempUtil, jsize_ValidationOnlyTempUtil)
	_ = this
	ValidationOnlyTempUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationOnlyTempUtil__m_view_1__pO(this int64, p_validationComponentInterface int64) int64 {
	var l_validationComponentInterface int64 = p_validationComponentInterface
	_ = l_validationComponentInterface
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ValidationOnlyTempUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(jm_getTransformInfoInterface_0(l_validationComponentInterface))), this, jr_literal(&jls_31561f353a43, "view()"))
			if (jexc != 0) {
				break
			}
		}
		return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationOnlyTempUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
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
var jls_95d0474112b5 int64 = 0
var jls_31561f353a43 int64 = 0

