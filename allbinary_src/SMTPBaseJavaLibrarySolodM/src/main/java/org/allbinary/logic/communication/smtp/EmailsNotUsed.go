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
// jclass EmailsNotUsed extends Object implements DomNodeInterface
// jfield EmailsNotUsed logUtil commonStrings emailInfoVector
var EmailsNotUsed__sinit int64 = 0
func EmailsNotUsed__clinit() int64 {
	if (EmailsNotUsed__sinit != 0) {
		return 0
	}
	EmailsNotUsed__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func EmailsNotUsed__initFields(this int64) int64 {
	EmailsNotUsed__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	EmailsNotUsed__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailsNotUsed__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailsNotUsed__initFields(this)
	EmailsNotUsed__uset_emailInfoVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailsNotUsed__new_0() int64 {
	EmailsNotUsed__clinit()
	var this int64 = jnew(jcid_EmailsNotUsed, jsize_EmailsNotUsed)
	_ = this
	EmailsNotUsed__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EmailsNotUsed__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(EmailsNotUsed__uget_logUtil(this), jgetf_START(EmailsNotUsed__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
			if (jexc != 0) {
				break
			}
		}
		var l_node int64 = jm_createElement_1__hS(l_document, EmailData__sget_NAME())
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(EmailsNotUsed__uget_emailInfoVector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70765 bool = true
			_ = jfirst_N70765
			for {
				if (!jfirst_N70765) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70765 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_email int64 = jm_get_1__hI(EmailsNotUsed__uget_emailInfoVector(this), l_index)
				_ = l_email
				if (jexc != 0) {
					break
				}
				var l_emailNode int64 = jm_toXmlNode_1__hO(l_email, l_document)
				_ = l_emailNode
				if (jexc != 0) {
					break
				}
				if jt(jb((l_emailNode != 0))) {
					jm_appendChild_1__hO(l_node, l_emailNode)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(EmailsNotUsed__uget_logUtil(this), jgetf_END(EmailsNotUsed__uget_commonStrings(this)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"))
			if (jexc != 0) {
				break
			}
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(EmailsNotUsed__uget_logUtil(this), jgetf_EXCEPTION(EmailsNotUsed__uget_commonStrings(this)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		var l_error int64 = jr_literal(&jls_511590975963, "Error Processing Order.  Please contact us if error persists.<p/>")
		_ = l_error
		return BasicErrorNodeUtil__s_get_2__hOS(l_document, l_error)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_8cdc0846775d int64 = 0
var jls_e6b273956054 int64 = 0
var jls_511590975963 int64 = 0

