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
// jclass Email extends Object implements EmailInterface
// jfield Email logUtil commonStrings msg properties bs isDebug
var Email__sinit int64 = 0
var Email__sv_DEBUG int64 = 0
func Email__sget_DEBUG() int64 {
	Email__clinit()
	return Email__sv_DEBUG
	return 0
}
func Email__sset_DEBUG(v int64) int64 {
	Email__clinit()
	Email__sv_DEBUG = v
	return v
	return 0
}
var Email__sv_SMTP_HOST int64 = 0
func Email__sget_SMTP_HOST() int64 {
	Email__clinit()
	return Email__sv_SMTP_HOST
	return 0
}
func Email__sset_SMTP_HOST(v int64) int64 {
	Email__clinit()
	Email__sv_SMTP_HOST = v
	return v
	return 0
}
var Email__sv_SMTP_PORT int64 = 0
func Email__sget_SMTP_PORT() int64 {
	Email__clinit()
	return Email__sv_SMTP_PORT
	return 0
}
func Email__sset_SMTP_PORT(v int64) int64 {
	Email__clinit()
	Email__sv_SMTP_PORT = v
	return v
	return 0
}
var Email__sv_SMTP_USER int64 = 0
func Email__sget_SMTP_USER() int64 {
	Email__clinit()
	return Email__sv_SMTP_USER
	return 0
}
func Email__sset_SMTP_USER(v int64) int64 {
	Email__clinit()
	Email__sv_SMTP_USER = v
	return v
	return 0
}
var Email__sv_SMTP_RETURN_ADDRESS int64 = 0
func Email__sget_SMTP_RETURN_ADDRESS() int64 {
	Email__clinit()
	return Email__sv_SMTP_RETURN_ADDRESS
	return 0
}
func Email__sset_SMTP_RETURN_ADDRESS(v int64) int64 {
	Email__clinit()
	Email__sv_SMTP_RETURN_ADDRESS = v
	return v
	return 0
}
var Email__sv_SMTP_LOCAL_HOST int64 = 0
func Email__sget_SMTP_LOCAL_HOST() int64 {
	Email__clinit()
	return Email__sv_SMTP_LOCAL_HOST
	return 0
}
func Email__sset_SMTP_LOCAL_HOST(v int64) int64 {
	Email__clinit()
	Email__sv_SMTP_LOCAL_HOST = v
	return v
	return 0
}
func Email__clinit() int64 {
	if (Email__sinit != 0) {
		return 0
	}
	Email__sinit = 1
	Object__clinit()
	Email__sv_DEBUG = jr_literal(&jls_230cf2fd5cad, "mail.debug")
	Email__sv_SMTP_HOST = jr_literal(&jls_55bc89bf1148, "mail.smtp.host")
	Email__sv_SMTP_PORT = jr_literal(&jls_3f2afe0a2002, "mail.smtp.port")
	Email__sv_SMTP_USER = jr_literal(&jls_307c71299e0b, "mail.smtp.user")
	Email__sv_SMTP_RETURN_ADDRESS = jr_literal(&jls_5769ddbada92, "mail.from")
	Email__sv_SMTP_LOCAL_HOST = jr_literal(&jls_ed5f5a1d6e04, "mail.smtp.localhost")
	return 0
	return 0
}
func Email__initFields(this int64) int64 {
	Email__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Email__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Email__init_7(this int64, p_from int64, p_to int64, p_subject int64, p_server int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	var l_from int64 = p_from
	_ = l_from
	var l_to int64 = p_to
	_ = l_to
	var l_subject int64 = p_subject
	_ = l_subject
	var l_server int64 = p_server
	_ = l_server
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
	Email__initFields(this)
	Email__uset_isDebug(this, 0)
	jm_init_7__hSSSSSSS(this, l_from, l_to, l_subject, l_server, l_textBody, l_htmlAttachment, l_contentBase)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Email__new_7(p_from int64, p_to int64, p_subject int64, p_server int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	Email__clinit()
	var this int64 = jnew(jcid_Email, jsize_Email)
	_ = this
	Email__init_7(this, p_from, p_to, p_subject, p_server, p_textBody, p_htmlAttachment, p_contentBase)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Email__init_8(this int64, p_from int64, p_to int64, p_subject int64, p_server int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64, p_isDebug int64) int64 {
	var l_from int64 = p_from
	_ = l_from
	var l_to int64 = p_to
	_ = l_to
	var l_subject int64 = p_subject
	_ = l_subject
	var l_server int64 = p_server
	_ = l_server
	var l_textBody int64 = p_textBody
	_ = l_textBody
	var l_htmlAttachment int64 = p_htmlAttachment
	_ = l_htmlAttachment
	var l_contentBase int64 = p_contentBase
	_ = l_contentBase
	var l_isDebug int64 = p_isDebug
	_ = l_isDebug
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Email__initFields(this)
	Email__uset_isDebug(this, l_isDebug)
	jm_init_7__hSSSSSSS(this, l_from, l_to, l_subject, l_server, l_textBody, l_htmlAttachment, l_contentBase)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Email__new_8(p_from int64, p_to int64, p_subject int64, p_server int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64, p_isDebug int64) int64 {
	Email__clinit()
	var this int64 = jnew(jcid_Email, jsize_Email)
	_ = this
	Email__init_8(this, p_from, p_to, p_subject, p_server, p_textBody, p_htmlAttachment, p_contentBase, p_isDebug)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Email__m_init_7__pSSSSSSS(this int64, p_from int64, p_to int64, p_subject int64, p_server int64, p_textBody int64, p_htmlAttachment int64, p_contentBase int64) int64 {
	var l_from int64 = p_from
	_ = l_from
	var l_to int64 = p_to
	_ = l_to
	var l_subject int64 = p_subject
	_ = l_subject
	var l_server int64 = p_server
	_ = l_server
	var l_textBody int64 = p_textBody
	_ = l_textBody
	var l_htmlAttachment int64 = p_htmlAttachment
	_ = l_htmlAttachment
	var l_contentBase int64 = p_contentBase
	_ = l_contentBase
	for {
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			break
		}
		var jif1 int64 = 0
		if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_htmlAttachment))) {
			jif1 = 2
		} else {
			jif1 = 1
		}
		var l_mimeBodyParts int64 = jr_newArray(jif1)
		_ = l_mimeBodyParts
		if (jexc != 0) {
			break
		}
		jr_aset(l_mimeBodyParts, 0, MimeBodyPart__new_0())
		if (jexc != 0) {
			break
		}
		jm_setText_1__hS(jr_aget(l_mimeBodyParts, 0), l_textBody)
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_htmlAttachment))) {
			var l_internetHeaders int64 = InternetHeaders__new_0()
			_ = l_internetHeaders
			if (jexc != 0) {
				break
			}
			jm_addHeader_2__hSS(l_internetHeaders, jr_literal(&jls_1808420801d6, "Content-Type"), jr_literal(&jls_a25bab693fe8, "text/html"))
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_contentBase))) {
				jm_addHeader_2__hSS(l_internetHeaders, jr_literal(&jls_aaf6ed18cdae, "Content-Base"), l_contentBase)
				if (jexc != 0) {
					break
				}
			}
			jr_aset(l_mimeBodyParts, 1, MimeBodyPart__new_2(l_internetHeaders, jm_getBytes_0(l_htmlAttachment)))
			if (jexc != 0) {
				break
			}
		}
		jm_init_8__hSOAAAASA(this, l_server, 0, jr_aput(jr_newArray(1), 0, InternetAddress__new_1(l_from)), jr_aput(jr_newArray(1), 0, InternetAddress__new_1(l_to)), 0, 0, l_subject, l_mimeBodyParts)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(Email__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_0dae716b6030, "emailConstructor"), l_e)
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
func Email__m_init_8__pSOAAAASA(this int64, p_server int64, p_authenticator int64, p_addresses_from int64, p_addresses_to int64, p_addresses_cc int64, p_addresses_bcc int64, p_subject int64, p_mimeBodyParts int64) int64 {
	var l_server int64 = p_server
	_ = l_server
	var l_authenticator int64 = p_authenticator
	_ = l_authenticator
	var l_addresses_from int64 = p_addresses_from
	_ = l_addresses_from
	var l_addresses_to int64 = p_addresses_to
	_ = l_addresses_to
	var l_addresses_cc int64 = p_addresses_cc
	_ = l_addresses_cc
	var l_addresses_bcc int64 = p_addresses_bcc
	_ = l_addresses_bcc
	var l_subject int64 = p_subject
	_ = l_subject
	var l_mimeBodyParts int64 = p_mimeBodyParts
	_ = l_mimeBodyParts
	Email__uset_properties(this, Properties__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(Email__uget_properties(this), Email__sget_SMTP_HOST(), l_server)
	if (jexc != 0) {
		return 0
	}
	for {
		var l_hostName int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		_ = l_hostName
		if (jexc != 0) {
			break
		}
		if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_hostName)) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(Email__uget_logUtil(this), jr_literal(&jls_a55cee4b24f6, "Unable to get HostName so using fake"), this, jr_literal(&jls_9fb716096a11, "init()"))
				if (jexc != 0) {
					break
				}
			}
			jm_put_2__hSS(Email__uget_properties(this), Email__sget_SMTP_LOCAL_HOST(), jr_literal(&jls_c40781bb2849, "FakeHostName"))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(Email__uget_logUtil(this), jr_literal(&jls_68e2be68676a, "Continuing on Exception: Unable to get HostName"), this, jr_literal(&jls_9fb716096a11, "init()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jm_put_2__hSS(Email__uget_properties(this), Email__sget_SMTP_LOCAL_HOST(), jr_literal(&jls_c40781bb2849, "FakeHostName"))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(Email__uget_isDebug(this)) {
		jm_put_2__hSS(Email__uget_properties(this), Email__sget_DEBUG(), jr_literal(&jls_ebc576222020, "true"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_session int64 = Session__s_getInstance_2__hOO(Email__uget_properties(this), l_authenticator)
	_ = l_session
	if (jexc != 0) {
		return 0
	}
	if jt(Email__uget_isDebug(this)) {
		jm_setDebug_1__hZ(l_session, 1)
		if (jexc != 0) {
			return 0
		}
		Email__uset_bs(this, ByteArrayOutputStream__new_0())
		if (jexc != 0) {
			return 0
		}
		var l_printStream int64 = PrintStream__new_1(Email__uget_bs(this))
		_ = l_printStream
		if (jexc != 0) {
			return 0
		}
		jm_setDebugOut_1__hO(l_session, l_printStream)
		if (jexc != 0) {
			return 0
		}
	}
	Email__uset_msg(this, MimeMessage__new_1(l_session))
	if (jexc != 0) {
		return 0
	}
	jm_addFrom_1__hA(Email__uget_msg(this), l_addresses_from)
	if (jexc != 0) {
		return 0
	}
	jm_setRecipients_2__hSA(Email__uget_msg(this), jgetf_TO(Message__sget_RecipientType()), l_addresses_to)
	if (jexc != 0) {
		return 0
	}
	jm_setRecipients_2__hSA(Email__uget_msg(this), jgetf_CC(Message__sget_RecipientType()), l_addresses_cc)
	if (jexc != 0) {
		return 0
	}
	jm_setRecipients_2__hSA(Email__uget_msg(this), jgetf_BCC(Message__sget_RecipientType()), l_addresses_bcc)
	if (jexc != 0) {
		return 0
	}
	jm_setSubject_1__hS(Email__uget_msg(this), l_subject)
	if (jexc != 0) {
		return 0
	}
	var l_mimeMultipart int64 = MimeMultipart__new_0()
	_ = l_mimeMultipart
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N76035 bool = true
		_ = jfirst_N76035
		for {
			if (!jfirst_N76035) {
				l_i = ji((l_i + 1))
			}
			jfirst_N76035 = false
			if (!jt(jb((l_i < jr_alen(l_mimeBodyParts))))) {
				break
			}
			jm_addBodyPart_1__hO(l_mimeMultipart, jr_aget(l_mimeBodyParts, l_i))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_setContent_1__hO(Email__uget_msg(this), l_mimeMultipart)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Email__m_getMimeMessage_0(this int64) int64 {
	return Email__uget_msg(this)
	return 0
	return 0
}
func Email__m_getDebugInfo_0(this int64) int64 {
	if jt(Email__uget_isDebug(this)) {
		return jr_concat(jr_literal(&jls_68d41d09dfd4, "More Logging Before This To Standard Out: "), jr_strOf(jr_newString1(jm_toString_0(Email__uget_bs(this)))))
	} else {
		return jr_literal(&jls_175729e03976, "Debugging Is Off")
	}
	return 0
	return 0
}
func Email__m_log_0(this int64) int64 {
	return jr_concat(jr_literal(&jls_5666d00bd718, "\x0aHashMap: "), jm_toString_0(jm_toHashMap_0(this)))
	return 0
	return 0
}
func Email__m_toHashMap_0(this int64) int64 {
	for {
		var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSO(l_hashMap, EmailData__sget_SERVER(), jm_get_1__hS(Email__uget_properties(this), Email__sget_SMTP_HOST()))
		if (jexc != 0) {
			break
		}
		var l_addresses int64 = jm_getFrom_0(Email__uget_msg(this))
		_ = l_addresses
		if (jexc != 0) {
			break
		}
		if jt(jb((l_addresses != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N76853 bool = true
				_ = jfirst_N76853
				for {
					if (!jfirst_N76853) {
						l_index = ji((l_index + 1))
					}
					jfirst_N76853 = false
					if (!jt(jb((l_index < jr_alen(l_addresses))))) {
						break
					}
					jm_put_2__hSS(l_hashMap, EmailData__sget_FROM(), jm_toString_0(jr_aget(l_addresses, l_index)))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		l_addresses = jm_getRecipients_1__hS(Email__uget_msg(this), jgetf_TO(Message__sget_RecipientType()))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_addresses != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77092 bool = true
				_ = jfirst_N77092
				for {
					if (!jfirst_N77092) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77092 = false
					if (!jt(jb((l_index < jr_alen(l_addresses))))) {
						break
					}
					jm_put_2__hSS(l_hashMap, EmailData__sget_TO(), jm_toString_0(jr_aget(l_addresses, l_index)))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		l_addresses = jm_getRecipients_1__hS(Email__uget_msg(this), jgetf_CC(Message__sget_RecipientType()))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_addresses != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77331 bool = true
				_ = jfirst_N77331
				for {
					if (!jfirst_N77331) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77331 = false
					if (!jt(jb((l_index < jr_alen(l_addresses))))) {
						break
					}
					jm_put_2__hSS(l_hashMap, EmailData__sget_CC(), jm_toString_0(jr_aget(l_addresses, l_index)))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		l_addresses = jm_getRecipients_1__hS(Email__uget_msg(this), jgetf_BCC(Message__sget_RecipientType()))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_addresses != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77570 bool = true
				_ = jfirst_N77570
				for {
					if (!jfirst_N77570) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77570 = false
					if (!jt(jb((l_index < jr_alen(l_addresses))))) {
						break
					}
					jm_put_2__hSS(l_hashMap, EmailData__sget_BCC(), jm_toString_0(jr_aget(l_addresses, l_index)))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		jm_put_2__hSU(l_hashMap, EmailData__sget_SUBJECT(), jm_getSubject_0(Email__uget_msg(this)))
		if (jexc != 0) {
			break
		}
		var l_mimeMultipart int64 = jm_getContent_0(Email__uget_msg(this))
		_ = l_mimeMultipart
		if (jexc != 0) {
			break
		}
		if jt(jb((l_mimeMultipart != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77859 bool = true
				_ = jfirst_N77859
				for {
					if (!jfirst_N77859) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77859 = false
					if (!jt(jb((l_index < jm_getCount_0(l_mimeMultipart))))) {
						break
					}
					var l_content int64 = jm_getContent_0(jm_getBodyPart_1__hI(l_mimeMultipart, l_index))
					_ = l_content
					if (jexc != 0) {
						break
					}
					jm_put_2__hSS(l_hashMap, EmailData__sget_CONTENT(), l_content)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		return l_hashMap
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(Email__uget_logUtil(this), jgetf_EXCEPTION(Email__uget_commonStrings(this)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"), l_e)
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
func Email__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, EmailData__sget_NAME(), jm_toHashMap_0(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func Email__m_toXmlDoc_0(this int64) int64 {
	jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_230cf2fd5cad int64 = 0
var jls_55bc89bf1148 int64 = 0
var jls_3f2afe0a2002 int64 = 0
var jls_307c71299e0b int64 = 0
var jls_5769ddbada92 int64 = 0
var jls_ed5f5a1d6e04 int64 = 0
var jls_1808420801d6 int64 = 0
var jls_a25bab693fe8 int64 = 0
var jls_aaf6ed18cdae int64 = 0
var jls_0dae716b6030 int64 = 0
var jls_a55cee4b24f6 int64 = 0
var jls_9fb716096a11 int64 = 0
var jls_c40781bb2849 int64 = 0
var jls_68e2be68676a int64 = 0
var jls_ebc576222020 int64 = 0
var jls_68d41d09dfd4 int64 = 0
var jls_175729e03976 int64 = 0
var jls_5666d00bd718 int64 = 0
var jls_07ac7199ab67 int64 = 0

