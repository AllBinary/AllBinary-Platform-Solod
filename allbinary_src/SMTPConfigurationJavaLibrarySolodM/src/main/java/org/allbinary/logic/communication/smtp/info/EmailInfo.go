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
// jpackage org.allbinary.logic.communication.smtp.info
// jclass EmailInfo extends Object
// jfield EmailInfo logUtil basicEmailInfo htmlAttachment contentBase
var EmailInfo__sinit int64 = 0
func EmailInfo__clinit() int64 {
	if (EmailInfo__sinit != 0) {
		return 0
	}
	EmailInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func EmailInfo__initFields(this int64) int64 {
	EmailInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailInfo__init_1(this int64, p_basicEmailInfo int64) int64 {
	var l_basicEmailInfo int64 = p_basicEmailInfo
	_ = l_basicEmailInfo
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailInfo__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(EmailInfo__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	jm_init_3__hONN(this, l_basicEmailInfo, 0, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailInfo__new_1(p_basicEmailInfo int64) int64 {
	EmailInfo__clinit()
	var this int64 = jnew(jcid_EmailInfo, jsize_EmailInfo)
	_ = this
	EmailInfo__init_1(this, p_basicEmailInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EmailInfo__init_3(this int64, p_basicEmailInfo int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	var l_basicEmailInfo int64 = p_basicEmailInfo
	_ = l_basicEmailInfo
	var l_htmlAttachment int64 = p_htmlAttachment
	_ = l_htmlAttachment
	var l_contentBase int64 = p_contentBase
	_ = l_contentBase
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailInfo__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(EmailInfo__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	jm_init_3__hONN(this, l_basicEmailInfo, 0, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailInfo__new_3(p_basicEmailInfo int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	EmailInfo__clinit()
	var this int64 = jnew(jcid_EmailInfo, jsize_EmailInfo)
	_ = this
	EmailInfo__init_3(this, p_basicEmailInfo, p_htmlAttachment, p_contentBase)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EmailInfo__m_init_3__pOSS(this int64, p_basicEmailInfo int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	var l_basicEmailInfo int64 = p_basicEmailInfo
	_ = l_basicEmailInfo
	var l_htmlAttachment int64 = p_htmlAttachment
	_ = l_htmlAttachment
	var l_contentBase int64 = p_contentBase
	_ = l_contentBase
	EmailInfo__uset_basicEmailInfo(this, l_basicEmailInfo)
	EmailInfo__uset_htmlAttachment(this, l_htmlAttachment)
	EmailInfo__uset_contentBase(this, l_contentBase)
	return 0
	return 0
}
func EmailInfo__m_getBasicEmailInfo_0(this int64) int64 {
	return EmailInfo__uget_basicEmailInfo(this)
	return 0
	return 0
}
func EmailInfo__m_getHtmlAttachment_0(this int64) int64 {
	return EmailInfo__uget_htmlAttachment(this)
	return 0
	return 0
}
func EmailInfo__m_getContentBase_0(this int64) int64 {
	return EmailInfo__uget_contentBase(this)
	return 0
	return 0
}
func EmailInfo__m_toString_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_e7f0871e2f6b, "Email Info: \x0a "), jm_toString_0(jm_getBasicEmailInfo_0(this)))
	return 0
	return 0
}
var jls_e7f0871e2f6b int64 = 0

