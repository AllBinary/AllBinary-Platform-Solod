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
// jpackage org.allbinary.business.user.commerce.money.payment.types
// jclass PaymentTypeUtil extends Object
// jfield PaymentTypeUtil logUtil commonStrings PAYMENTGATEWAYFILEPATHSTRING SHIPPINGMETHODSFILENAME defaultName paymentTypeVector
var PaymentTypeUtil__sinit int64 = 0
var PaymentTypeUtil__sv_instance int64 = 0
func PaymentTypeUtil__sget_instance() int64 {
	PaymentTypeUtil__clinit()
	return PaymentTypeUtil__sv_instance
	return 0
}
func PaymentTypeUtil__sset_instance(v int64) int64 {
	PaymentTypeUtil__clinit()
	PaymentTypeUtil__sv_instance = v
	return v
	return 0
}
func PaymentTypeUtil__clinit() int64 {
	if (PaymentTypeUtil__sinit != 0) {
		return 0
	}
	PaymentTypeUtil__sinit = 1
	Object__clinit()
	PaymentTypeUtil__sv_instance = PaymentTypeUtil__new_0()
	return 0
	return 0
}
func PaymentTypeUtil__initFields(this int64) int64 {
	PaymentTypeUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__uset_SHIPPINGMETHODSFILENAME(this, jr_literal(&jls_684cb4d294a9, "paymentGatewayTypes.xml"))
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__uset_defaultName(this, 0)
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__uset_paymentTypeVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTypeUtil__s_getInstance_0() int64 {
	PaymentTypeUtil__clinit()
	return PaymentTypeUtil__sget_instance()
	return 0
	return 0
}
func PaymentTypeUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_sep int64 = jgetf_SEPARATOR(AbPathData__s_getInstance_0())
	_ = l_sep
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_af789b35c3fe, "generic"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fb6d598c9cc9, "user"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fa6365032c59, "commerce"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1495dc4753bc, "money"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0f636cb3633d, "payment"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c6419738ac01, "gateway"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	PaymentTypeUtil__uset_PAYMENTGATEWAYFILEPATHSTRING(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTypeUtil__new_0() int64 {
	PaymentTypeUtil__clinit()
	var this int64 = jnew(jcid_PaymentTypeUtil, jsize_PaymentTypeUtil)
	_ = this
	PaymentTypeUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTypeUtil__m_add_1__pO(this int64, p_paymentType int64) int64 {
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	jm_add_1__hO(PaymentTypeUtil__uget_paymentTypeVector(this), l_paymentType)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTypeUtil__m_get_1__pS(this int64, p_paymentTypeString int64) int64 {
	var l_paymentTypeString int64 = p_paymentTypeString
	_ = l_paymentTypeString
	var l_size int64 = jm_size_0(PaymentTypeUtil__uget_paymentTypeVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N72947 bool = true
		_ = jfirst_N72947
		for {
			if (!jfirst_N72947) {
				l_i = ji((l_i + 1))
			}
			jfirst_N72947 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_paymentType int64 = jm_get_1__hI(PaymentTypeUtil__uget_paymentTypeVector(this), l_i)
			_ = l_paymentType
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getName_0(jm_getBasicPaymentType_0(l_paymentType)), l_paymentTypeString) == 0))) {
				return l_paymentType
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(jr_literal(&jls_3e4d1913e0c1, "Unknown PaymentType: "), l_paymentTypeString)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTypeUtil__m_initDefault_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PaymentTypeUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_4329a15fbcfd, "initDefault Payment: "), PaymentTypeUtil__uget_defaultName(this)), this, jr_literal(&jls_5468c0cb0451, "initDefault"))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), PaymentTypeUtil__uget_defaultName(this))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_storeName)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, PaymentTypeUtil__uget_PAYMENTGATEWAYFILEPATHSTRING(this))
		if (jexc != 0) {
			return 0
		}
		var l_abPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), PaymentTypeUtil__uget_SHIPPINGMETHODSFILENAME(this))
		_ = l_abPath
		if (jexc != 0) {
			return 0
		}
		var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0())), l_abPath)
		_ = l_data
		if (jexc != 0) {
			return 0
		}
		var l_document int64 = DomDocumentHelper__s_create_1__hS(l_data)
		_ = l_document
		if (jexc != 0) {
			return 0
		}
		var l_nodeList int64 = jm_getElementsByTagName_1__hS(l_document, PaymentGatewaysData__sget_NAME())
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N73966 bool = true
			_ = jfirst_N73966
			for {
				if (!jfirst_N73966) {
					l_index = ji((l_index + 1))
				}
				jfirst_N73966 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_node
				if (jexc != 0) {
					break
				}
				var l_defaultPaymentGatewayNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_DEFAULT(EntryData__s_getInstance_0()), jm_getChildNodes_0(l_node))
				_ = l_defaultPaymentGatewayNode
				if (jexc != 0) {
					break
				}
				var l_defaultPaymentGatewayNodeValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_defaultPaymentGatewayNode)
				_ = l_defaultPaymentGatewayNodeValue
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(PaymentTypeUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_13cfe2ac4deb, "DefaultPaymentGatewayNodeValue: "), l_defaultPaymentGatewayNodeValue), this, jr_literal(&jls_5468c0cb0451, "initDefault"))
					if (jexc != 0) {
						break
					}
				}
				if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_defaultPaymentGatewayNodeValue))) {
					PaymentTypeUtil__uset_defaultName(this, l_defaultPaymentGatewayNodeValue)
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func PaymentTypeUtil__m_getDefault_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PaymentTypeUtil__uget_logUtil(this), jgetf_START(PaymentTypeUtil__uget_commonStrings(this)), this, jr_literal(&jls_ca17f7b612fd, "getDefault"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_initDefault_1__hS(this, l_storeName)
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), PaymentTypeUtil__uget_defaultName(this)))) {
		return jm_get_1__hS(this, PaymentTypeUtil__uget_defaultName(this))
	}
	jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c2bcba3477d7, "No Default: "), PaymentTypeUtil__uget_defaultName(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTypeUtil__m_isContain_1__pO(this int64, p_paymentType int64) int64 {
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	return jm_contains_1__hO(PaymentTypeUtil__uget_paymentTypeVector(this), l_paymentType)
	return 0
	return 0
}
func PaymentTypeUtil__m_difference_1__pO(this int64, p_a_PaymentTypeVector int64) int64 {
	var l_a_PaymentTypeVector int64 = p_a_PaymentTypeVector
	_ = l_a_PaymentTypeVector
	var l_diff int64 = BasicArrayListD__new_0()
	_ = l_diff
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(PaymentTypeUtil__uget_paymentTypeVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N74984 bool = true
		_ = jfirst_N74984
		for {
			if (!jfirst_N74984) {
				l_i = ji((l_i + 1))
			}
			jfirst_N74984 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_paymentType int64 = jm_get_1__hI(PaymentTypeUtil__uget_paymentTypeVector(this), l_i)
			_ = l_paymentType
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_contains_1__hO(l_a_PaymentTypeVector, l_paymentType))) {
				jm_add_1__hO(l_diff, l_paymentType)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_diff
	return 0
	return 0
}
var jls_684cb4d294a9 int64 = 0
var jls_af789b35c3fe int64 = 0
var jls_fb6d598c9cc9 int64 = 0
var jls_fa6365032c59 int64 = 0
var jls_1495dc4753bc int64 = 0
var jls_0f636cb3633d int64 = 0
var jls_c6419738ac01 int64 = 0
var jls_3e4d1913e0c1 int64 = 0
var jls_4329a15fbcfd int64 = 0
var jls_5468c0cb0451 int64 = 0
var jls_13cfe2ac4deb int64 = 0
var jls_ca17f7b612fd int64 = 0
var jls_c2bcba3477d7 int64 = 0

