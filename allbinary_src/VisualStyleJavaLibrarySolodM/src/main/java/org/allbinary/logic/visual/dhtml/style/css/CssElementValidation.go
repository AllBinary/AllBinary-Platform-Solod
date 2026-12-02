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
// jpackage org.allbinary.logic.visual.dhtml.style.css
// jclass CssElementValidation extends CssElementView implements ValidationInterface
// jfield CssElementValidation logUtil
var CssElementValidation__sinit int64 = 0
func CssElementValidation__clinit() int64 {
	if (CssElementValidation__sinit != 0) {
		return 0
	}
	CssElementValidation__sinit = 1
	CssElementView__clinit()
	return 0
	return 0
}
func CssElementValidation__initFields(this int64) int64 {
	CssElementValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssElementValidation__init_0(this int64) int64 {
	CssElementView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssElementValidation__initFields(this)
	return 0
	return 0
}
func CssElementValidation__new_0() int64 {
	CssElementValidation__clinit()
	var this int64 = jnew(jcid_CssElementValidation, jsize_CssElementValidation)
	_ = this
	CssElementValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssElementValidation__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	CssElementView__init_1(this, l_node)
	if (jexc != 0) {
		return 0
	}
	CssElementValidation__initFields(this)
	return 0
	return 0
}
func CssElementValidation__new_1(p_node int64) int64 {
	CssElementValidation__clinit()
	var this int64 = jnew(jcid_CssElementValidation, jsize_CssElementValidation)
	_ = this
	CssElementValidation__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssElementValidation__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CssElementValidation__uget_logUtil(this), jr_literal(&jls_2fc5afb4ae6f, "CssElementValidation"), this, jgetf_IS_VALID(CssElementValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CssElementValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_83d9e5b1fb20, "CssElementValidation: "), jr_strOf(l_valid)), this, jgetf_IS_VALID(CssElementValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CssElementValidation__uget_logUtil(this), jr_literal(&jls_ae659080d3c7, "Failed to validate data"), this, jgetf_IS_VALID(CssElementValidation__uget_commonStrings(this)), l_e)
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
func CssElementValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, jm_getValue_0(this))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5dfd39a6123b, " Css Style is not valid."))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CssElementValidation__uget_logUtil(this), jr_literal(&jls_9015c58e1554, "Failed to generate validation info error"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_b1b71f4fd643, "Error Validating Data")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssElementValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CssElementValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_2fc5afb4ae6f int64 = 0
var jls_83d9e5b1fb20 int64 = 0
var jls_ae659080d3c7 int64 = 0
var jls_5dfd39a6123b int64 = 0
var jls_9015c58e1554 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_b1b71f4fd643 int64 = 0

