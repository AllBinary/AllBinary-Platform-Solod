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
// jpackage org.allbinary.logic.visual.transform.template.customizer.includes.style.css.template.retail
// jclass CssStyleValidation extends Validation implements DomNodeInterface
// jfield CssStyleValidation logUtil cssStyleElementVector
var CssStyleValidation__sinit int64 = 0
func CssStyleValidation__clinit() int64 {
	if (CssStyleValidation__sinit != 0) {
		return 0
	}
	CssStyleValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func CssStyleValidation__initFields(this int64) int64 {
	CssStyleValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssStyleValidation__init_0(this int64) int64 {
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssStyleValidation__initFields(this)
	CssStyleValidation__uset_cssStyleElementVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssStyleValidation__new_0() int64 {
	CssStyleValidation__clinit()
	var this int64 = jnew(jcid_CssStyleValidation, jsize_CssStyleValidation)
	_ = this
	CssStyleValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssStyleValidation__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssStyleValidation__initFields(this)
	CssStyleValidation__uset_cssStyleElementVector(this, jm_getInstance_1__hO(StylesValidationFactory__s_getInstance_0(), l_document))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssStyleValidation__new_1(p_document int64) int64 {
	CssStyleValidation__clinit()
	var this int64 = jnew(jcid_CssStyleValidation, jsize_CssStyleValidation)
	_ = this
	CssStyleValidation__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssStyleValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssStyleValidation__initFields(this)
	CssStyleValidation__uset_cssStyleElementVector(this, StylesValidationFactory__s_getInstance_1__hO(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssStyleValidation__new_b_1(p_hashMap int64) int64 {
	CssStyleValidation__clinit()
	var this int64 = jnew(jcid_CssStyleValidation, jsize_CssStyleValidation)
	_ = this
	CssStyleValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssStyleValidation__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CssStyleValidation__uget_logUtil(this), jgetf_START(CssStyleValidation__uget_commonStrings(this)), this, jgetf_IS_VALID(CssStyleValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_size int64 = jm_size_0(CssStyleValidation__uget_cssStyleElementVector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N70899 bool = true
			_ = jfirst_N70899
			for {
				if (!jfirst_N70899) {
					l_i = ji((l_i + 1))
				}
				jfirst_N70899 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_styleValidationInterface int64 = jm_get_1__hI(CssStyleValidation__uget_cssStyleElementVector(this), l_i)
				_ = l_styleValidationInterface
				if (jexc != 0) {
					break
				}
				if jt(jnot(jm_booleanValue_0(jm_isValid_0(l_styleValidationInterface)))) {
					l_isValid = 0
				}
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CssStyleValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_b16cac5d7499, "End: "), jr_strOf(l_isValid)), this, jgetf_IS_VALID(CssStyleValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_isValid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CssStyleValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(CssStyleValidation__uget_commonStrings(this)), l_e)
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
func CssStyleValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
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
			jm_put_4__hSOSU(CssStyleValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func CssStyleValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CssStyleValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func CssStyleValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(StylesData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_styleNode int64 = jm_createElement_1__hS(l_document, jgetf_NAME(StyleData__s_getInstance_0()))
	_ = l_styleNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_node, l_styleNode)
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(CssStyleValidation__uget_cssStyleElementVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N72013 bool = true
		_ = jfirst_N72013
		for {
			if (!jfirst_N72013) {
				l_i = ji((l_i + 1))
			}
			jfirst_N72013 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_styleDomNodeInterface int64 = jm_get_1__hI(CssStyleValidation__uget_cssStyleElementVector(this), l_i)
			_ = l_styleDomNodeInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_styleNode, jm_toXmlNode_1__hO(l_styleDomNodeInterface, l_document))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_b16cac5d7499 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

