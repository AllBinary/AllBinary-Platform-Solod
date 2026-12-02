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
// jpackage views.admin.storefront
// jclass DeleteValidationStoreFrontView extends StoreFrontComponent implements ValidationComponentInterface
// jfield DeleteValidationStoreFrontView logUtil
var DeleteValidationStoreFrontView__sinit int64 = 0
func DeleteValidationStoreFrontView__clinit() int64 {
	if (DeleteValidationStoreFrontView__sinit != 0) {
		return 0
	}
	DeleteValidationStoreFrontView__sinit = 1
	StoreFrontComponent__clinit()
	return 0
	return 0
}
func DeleteValidationStoreFrontView__initFields(this int64) int64 {
	DeleteValidationStoreFrontView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteValidationStoreFrontView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	StoreFrontComponent__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	DeleteValidationStoreFrontView__initFields(this)
	return 0
	return 0
}
func DeleteValidationStoreFrontView__new_1(p_transformInfoInterface int64) int64 {
	DeleteValidationStoreFrontView__clinit()
	var this int64 = jnew(jcid_DeleteValidationStoreFrontView, jsize_DeleteValidationStoreFrontView)
	_ = this
	DeleteValidationStoreFrontView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DeleteValidationStoreFrontView__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		if jt(jb((jm_isNameValid_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this)) == 0))) {
			l_valid = 0
		}
		if jt(jb((StoreFrontFactory__s_getInstance_1__hS(jm_getName_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this))) == 0))) {
			l_valid = 0
		}
		DeleteValidationStoreFrontView__uset_newStoreFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(jm_getName_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this))))
		if (jexc != 0) {
			break
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DeleteValidationStoreFrontView__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(DeleteValidationStoreFrontView__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteValidationStoreFrontView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isNameValid_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jm_nameValidationInfo_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((StoreFrontFactory__s_getInstance_1__hS(jm_getName_0(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this))) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_strOf(DeleteValidationStoreFrontView__uget_newStoreFrontInterface(this)), jr_literal(&jls_123e550ab3c4, " does not exist.<br>")))
			if (jexc != 0) {
				break
			}
		}
		return jr_literal(&jls_7d84e8b74213, "Unkown Error")
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DeleteValidationStoreFrontView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteValidationStoreFrontView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DeleteValidationStoreFrontView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func DeleteValidationStoreFrontView__m_getTransformInfoInterface_0(this int64) int64 {
	return StoreFrontComponent__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_123e550ab3c4 int64 = 0
var jls_7d84e8b74213 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

