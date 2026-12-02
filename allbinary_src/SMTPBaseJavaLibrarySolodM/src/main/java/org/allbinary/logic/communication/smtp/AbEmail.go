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
// jpackage org.allbinary.logic.communication.smtp
// jclass AbEmail extends Object implements EmailInterface
// jfield AbEmail email
var AbEmail__sinit int64 = 0
func AbEmail__clinit() int64 {
	if (AbEmail__sinit != 0) {
		return 0
	}
	AbEmail__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbEmail__initFields(this int64) int64 {
	return 0
	return 0
}
func AbEmail__init_7(this int64, p_server int64, p_from int64, p_to int64, p_subject int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	var l_server int64 = p_server
	_ = l_server
	var l_from int64 = p_from
	_ = l_from
	var l_to int64 = p_to
	_ = l_to
	var l_subject int64 = p_subject
	_ = l_subject
	var l_textBody int64 = p_textBody
	_ = l_textBody
	var l_htmlAttachment int64 = p_htmlAttachment
	_ = l_htmlAttachment
	var l_contentBase int64 = p_contentBase
	_ = l_contentBase
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbEmail__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
		AbEmail__uset_email(this, Email__new_8(l_from, l_to, l_subject, l_server, l_textBody, l_htmlAttachment, l_contentBase, 1))
		if (jexc != 0) {
			return 0
		}
	} else {
		AbEmail__uset_email(this, Email__new_7(l_from, l_to, l_subject, l_server, l_textBody, l_htmlAttachment, l_contentBase))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AbEmail__new_7(p_server int64, p_from int64, p_to int64, p_subject int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	AbEmail__clinit()
	var this int64 = jnew(jcid_AbEmail, jsize_AbEmail)
	_ = this
	AbEmail__init_7(this, p_server, p_from, p_to, p_subject, p_textBody, p_htmlAttachment, p_contentBase)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbEmail__m_getMimeMessage_0(this int64) int64 {
	return jm_getMimeMessage_0(AbEmail__uget_email(this))
	return 0
	return 0
}
func AbEmail__m_getDebugInfo_0(this int64) int64 {
	return jm_getDebugInfo_0(AbEmail__uget_email(this))
	return 0
	return 0
}
func AbEmail__m_log_0(this int64) int64 {
	return jm_log_0(AbEmail__uget_email(this))
	return 0
	return 0
}
func AbEmail__m_toHashMap_0(this int64) int64 {
	return jm_toHashMap_0(AbEmail__uget_email(this))
	return 0
	return 0
}
func AbEmail__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return jm_toXmlNode_1__hO(AbEmail__uget_email(this), l_document)
	return 0
	return 0
}
func AbEmail__m_getEmail_0(this int64) int64 {
	return AbEmail__uget_email(this)
	return 0
	return 0
}
func AbEmail__m_toXmlDoc_0(this int64) int64 {
	return jm_toXmlDoc_0(AbEmail__uget_email(this))
	return 0
	return 0
}

