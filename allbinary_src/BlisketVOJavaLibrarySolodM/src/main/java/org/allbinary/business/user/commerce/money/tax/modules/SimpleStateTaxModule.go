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
// jpackage org.allbinary.business.user.commerce.money.tax.modules
// jclass SimpleStateTaxModule extends Object implements TaxModuleInterface
// jfield SimpleStateTaxModule logUtil commonStrings streetAddress storeFrontInterface ALL STATETAXPATH STATETAXFILE document
var SimpleStateTaxModule__sinit int64 = 0
func SimpleStateTaxModule__clinit() int64 {
	if (SimpleStateTaxModule__sinit != 0) {
		return 0
	}
	SimpleStateTaxModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func SimpleStateTaxModule__initFields(this int64) int64 {
	SimpleStateTaxModule__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__uset_ALL(this, jgetf_STAR(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__uset_STATETAXPATH(this, jr_literal(&jls_a351f3a47386, "/generic/taxes/"))
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__uset_STATETAXFILE(this, jr_literal(&jls_b41669cc9609, "stateTaxation.xml"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SimpleStateTaxModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__initFields(this)
	return 0
	return 0
}
func SimpleStateTaxModule__new_0() int64 {
	SimpleStateTaxModule__clinit()
	var this int64 = jnew(jcid_SimpleStateTaxModule, jsize_SimpleStateTaxModule)
	_ = this
	SimpleStateTaxModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SimpleStateTaxModule__m_getTaxRate_2__pOO(this int64, p_streetAddress int64, p_storeFrontInterface int64) int64 {
	var l_streetAddress int64 = p_streetAddress
	_ = l_streetAddress
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	SimpleStateTaxModule__uset_streetAddress(this, l_streetAddress)
	SimpleStateTaxModule__uset_storeFrontInterface(this, l_storeFrontInterface)
	var l_fileAbPath int64 = AbPath__new_2(jr_concat(jr_concat(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getName_0(SimpleStateTaxModule__uget_storeFrontInterface(this))), SimpleStateTaxModule__uget_STATETAXPATH(this)), SimpleStateTaxModule__uget_STATETAXFILE(this))
	_ = l_fileAbPath
	if (jexc != 0) {
		return 0
	}
	var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0())), l_fileAbPath)
	_ = l_data
	if (jexc != 0) {
		return 0
	}
	SimpleStateTaxModule__uset_document(this, DomDocumentHelper__s_create_1__hS(l_data))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAX(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(SimpleStateTaxModule__uget_logUtil(this), jr_concat(jr_literal(&jls_75e68176f689, "Tax Doc: "), XmlDocumentHelper__s_toString_1__hO(SimpleStateTaxModule__uget_document(this))), this, jr_literal(&jls_3706571259b0, "getTaxRate"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_state int64 = jm_getState_0(SimpleStateTaxModule__uget_streetAddress(this))
	_ = l_state
	if (jexc != 0) {
		return 0
	}
	var l_country int64 = jm_getCountry_0(SimpleStateTaxModule__uget_streetAddress(this))
	_ = l_country
	if (jexc != 0) {
		return 0
	}
	l_state = jm_toUpperCase_0(l_state)
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getElementsByTagName_1__hS(SimpleStateTaxModule__uget_document(this), TaxData__sget_NAME())
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72908 bool = true
		_ = jfirst_N72908
		for {
			if (!jfirst_N72908) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72908 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			var l_taxNodeChildren int64 = jm_getChildNodes_0(l_node)
			_ = l_taxNodeChildren
			if (jexc != 0) {
				break
			}
			var l_streetAddressNode int64 = DomSearchHelper__s_getNode_2__hSO(StreetAddressData__sget_NAME(), l_taxNodeChildren)
			_ = l_streetAddressNode
			if (jexc != 0) {
				break
			}
			var l_taxableStreetAddress int64 = StreetAddress__new_1(l_streetAddressNode)
			_ = l_taxableStreetAddress
			if (jexc != 0) {
				break
			}
			var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
			_ = l_stringValidationUtil
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_country))) && jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, jm_getCountry_0(l_taxableStreetAddress))))))) && jt(jb((jm_compareTo_1__hS(l_country, jm_getCountry_0(l_taxableStreetAddress)) == 0)))))) {
				if jt(jb((jt(jb((jt(jb((l_state != 0))) && jt(jb((jm_getState_0(l_taxableStreetAddress) != 0)))))) && jt(jb((jm_compareTo_1__hS(l_state, jm_getState_0(l_taxableStreetAddress)) == 0)))))) {
					var l_rateNode int64 = DomSearchHelper__s_getNode_2__hSO(TaxData__sget_RATE(), l_taxNodeChildren)
					_ = l_rateNode
					if (jexc != 0) {
						break
					}
					var l_taxRate int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_rateNode)
					_ = l_taxRate
					if (jexc != 0) {
						break
					}
					var l_taxRateFloat int64 = Float__new_1(jd((jf(jm_floatValue_0(Float__new_1(l_taxRate))) * jf(jd(0.01)))))
					_ = l_taxRateFloat
					if (jexc != 0) {
						break
					}
					return l_taxRateFloat
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return Float__new_1(0)
	return 0
	return 0
}
func SimpleStateTaxModule__m_isValid_2__pOO(this int64, p_streetAddress int64, p_storeFrontInterface int64) int64 {
	var l_streetAddress int64 = p_streetAddress
	_ = l_streetAddress
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	for {
		SimpleStateTaxModule__uset_streetAddress(this, l_streetAddress)
		SimpleStateTaxModule__uset_storeFrontInterface(this, l_storeFrontInterface)
		var l_fileAbPath int64 = AbPath__new_2(jr_concat(jr_concat(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getName_0(SimpleStateTaxModule__uget_storeFrontInterface(this))), SimpleStateTaxModule__uget_STATETAXPATH(this)), SimpleStateTaxModule__uget_STATETAXFILE(this))
		_ = l_fileAbPath
		if (jexc != 0) {
			break
		}
		var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0())), l_fileAbPath)
		_ = l_data
		if (jexc != 0) {
			break
		}
		SimpleStateTaxModule__uset_document(this, DomDocumentHelper__s_create_1__hS(l_data))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAX(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(SimpleStateTaxModule__uget_logUtil(this), jr_concat(jr_literal(&jls_75e68176f689, "Tax Doc: "), XmlDocumentHelper__s_toString_1__hO(SimpleStateTaxModule__uget_document(this))), this, jgetf_IS_VALID(SimpleStateTaxModule__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_country int64 = jm_getCountry_0(SimpleStateTaxModule__uget_streetAddress(this))
		_ = l_country
		if (jexc != 0) {
			break
		}
		var l_rootNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(SimpleStateTaxModule__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
		_ = l_rootNode
		if (jexc != 0) {
			break
		}
		var l_nodeList int64 = jm_getElementsByTagName_1__hS(SimpleStateTaxModule__uget_document(this), TaxData__sget_NAME())
		_ = l_nodeList
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N74525 bool = true
			_ = jfirst_N74525
			for {
				if (!jfirst_N74525) {
					l_index = ji((l_index + 1))
				}
				jfirst_N74525 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
				_ = l_node
				if (jexc != 0) {
					break
				}
				var l_taxNodeChildren int64 = jm_getChildNodes_0(l_node)
				_ = l_taxNodeChildren
				if (jexc != 0) {
					break
				}
				var l_streetAddressNode int64 = DomSearchHelper__s_getNode_2__hSO(StreetAddressData__sget_NAME(), l_taxNodeChildren)
				_ = l_streetAddressNode
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAX(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d4822897d3a4, "StreetAddress Node: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hU(l_stringBuffer, jm_getNodeName_0(l_streetAddressNode))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f095bf18c67, " Value: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hU(l_stringBuffer, jm_getNodeValue_0(l_streetAddressNode))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7d6217e505d3, " Number Of Children: "))
					if (jexc != 0) {
						break
					}
					jm_appendint_1__hU(l_stringBuffer, ji(jm_getLength_0(jm_getChildNodes_0(l_streetAddressNode))))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(SimpleStateTaxModule__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(SimpleStateTaxModule__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				var l_taxableStreetAddress int64 = StreetAddress__new_1(l_streetAddressNode)
				_ = l_taxableStreetAddress
				if (jexc != 0) {
					break
				}
				var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
				_ = l_stringValidationUtil
				if (jexc != 0) {
					break
				}
				if jt(jb((jt(jb((jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_country))) && jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, jm_getCountry_0(l_taxableStreetAddress))))))) && jt(jb((jm_compareTo_1__hS(jm_getCountry_0(l_taxableStreetAddress), SimpleStateTaxModule__uget_ALL(this)) == 0)))))) {
					return 1
				}
				if jt(jb((jt(jb((jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_country))) && jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, jm_getCountry_0(l_taxableStreetAddress))))))) && jt(jb((jm_compareTo_1__hS(l_country, jm_getCountry_0(l_taxableStreetAddress)) == 0)))))) {
					var l_state int64 = jm_getState_0(SimpleStateTaxModule__uget_streetAddress(this))
					_ = l_state
					if (jexc != 0) {
						break
					}
					if jt(jb((l_state != 0))) {
						return 1
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(SimpleStateTaxModule__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(SimpleStateTaxModule__uget_commonStrings(this)), l_e)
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
var jls_a351f3a47386 int64 = 0
var jls_b41669cc9609 int64 = 0
var jls_75e68176f689 int64 = 0
var jls_3706571259b0 int64 = 0
var jls_d4822897d3a4 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_7d6217e505d3 int64 = 0
var jls_bc0fab22a556 int64 = 0

