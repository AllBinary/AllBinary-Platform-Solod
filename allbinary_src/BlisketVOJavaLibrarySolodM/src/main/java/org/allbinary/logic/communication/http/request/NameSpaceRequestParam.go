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
// jpackage org.allbinary.logic.communication.http.request
// jclass NameSpaceRequestParam extends Object
// jfield NameSpaceRequestParam logUtil nameSpaceVector nameSpacePropertiesHashMap value
var NameSpaceRequestParam__sinit int64 = 0
func NameSpaceRequestParam__clinit() int64 {
	if (NameSpaceRequestParam__sinit != 0) {
		return 0
	}
	NameSpaceRequestParam__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func NameSpaceRequestParam__initFields(this int64) int64 {
	NameSpaceRequestParam__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NameSpaceRequestParam__init_2(this int64, p_nameSpace int64, p_value int64) int64 {
	var l_nameSpace int64 = p_nameSpace
	_ = l_nameSpace
	var l_value int64 = p_value
	_ = l_value
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParam__initFields(this)
	NameSpaceRequestParam__uset_nameSpaceVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParam__uset_nameSpacePropertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParam__uset_value(this, l_value)
	var l_beginIndex int64 = jm_indexOf_1__hS(l_nameSpace, NameSpaceRequestParamData__sget_NAME())
	_ = l_beginIndex
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_beginIndex < 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_7522956b7785, "Not a NameSpaceRequest")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_packages int64 = jm_substring_1__hI(l_nameSpace, ji((ji((l_beginIndex + jm_length_0(NameSpaceRequestParamData__sget_NAME()))) + jm_length_0(NameSpaceRequestParamData__sget_SEP()))))
	_ = l_packages
	if (jexc != 0) {
		return 0
	}
	var l_sepTokenizer int64 = Tokenizer__new_1(NameSpaceRequestParamData__sget_SEP())
	_ = l_sepTokenizer
	if (jexc != 0) {
		return 0
	}
	var l_nameSpaceWithPropertiesVector int64 = jm_getTokensFromString_2__hSO(l_sepTokenizer, l_packages, BasicArrayListD__new_0())
	_ = l_nameSpaceWithPropertiesVector
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_5607c21e4754, "\x0aSep Tokens: "), jm_toString_0(l_nameSpaceWithPropertiesVector)), this, jr_literal(&jls_4d810f35ce1c, "NameSpaceRequestParam()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_nameSpaceAndPropertiesTokenizer int64 = Tokenizer__new_1(NameSpaceRequestParamData__sget_PROPERTIES())
	_ = l_nameSpaceAndPropertiesTokenizer
	if (jexc != 0) {
		return 0
	}
	var l_packageIndex int64 = 0
	_ = l_packageIndex
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = 0
	_ = l_index
	var l_size int64 = jm_size_0(l_nameSpaceWithPropertiesVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	for jt(jb((l_index < l_size))) {
		var l_nameSpaceWithProperties int64 = jm_get_1__hI(l_nameSpaceWithPropertiesVector, jr_postinc(&l_index))
		_ = l_nameSpaceWithProperties
		if (jexc != 0) {
			break
		}
		jm_clear_0(l_list)
		if (jexc != 0) {
			break
		}
		var l_nameSpaceAndPropertiesVector int64 = jm_getTokensFromString_2__hSO(l_nameSpaceAndPropertiesTokenizer, l_nameSpaceWithProperties, l_list)
		_ = l_nameSpaceAndPropertiesVector
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_f628dad91c5a, "\x0aPackageName and PackageName Properties Tokens: "), jm_toString_0(l_nameSpaceAndPropertiesVector)), this, jr_literal(&jls_4d810f35ce1c, "NameSpaceRequestParam()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_size_0(l_nameSpaceAndPropertiesVector) > 0))) {
			var l_packageName int64 = jm_get_1__hI(l_nameSpaceAndPropertiesVector, 0)
			_ = l_packageName
			if (jexc != 0) {
				break
			}
			if jt(jb((l_packageName == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_93cb758d76c5, "Package Name Is Null")))
				if (jexc != 0) {
					break
				}
			}
			jm_add_1__hS(NameSpaceRequestParam__uget_nameSpaceVector(this), l_packageName)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_size_0(l_nameSpaceAndPropertiesVector) > 1))) {
				var l_properties int64 = jm_get_1__hI(l_nameSpaceAndPropertiesVector, 1)
				_ = l_properties
				if (jexc != 0) {
					break
				}
				var l_packagePropertiesHashMap int64 = jm_generatePackagePropertiesHashMap_1__hS(this, l_properties)
				_ = l_packagePropertiesHashMap
				if (jexc != 0) {
					break
				}
				jm_put_2__hSO(NameSpaceRequestParam__uget_nameSpacePropertiesHashMap(this), jr_strOfLong(l_packageIndex), l_packagePropertiesHashMap)
				if (jexc != 0) {
					break
				}
			}
			l_packageIndex = ji((l_packageIndex + 1))
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_3f560ba25661, "NameSpace: "), jm_toString_0(NameSpaceRequestParam__uget_nameSpaceVector(this))), this, jr_literal(&jls_4d810f35ce1c, "NameSpaceRequestParam()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func NameSpaceRequestParam__new_2(p_nameSpace int64, p_value int64) int64 {
	NameSpaceRequestParam__clinit()
	var this int64 = jnew(jcid_NameSpaceRequestParam, jsize_NameSpaceRequestParam)
	_ = this
	NameSpaceRequestParam__init_2(this, p_nameSpace, p_value)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NameSpaceRequestParam__m_getPackages_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_3f560ba25661, "NameSpace: "), jm_toString_0(NameSpaceRequestParam__uget_nameSpaceVector(this))), this, jr_literal(&jls_a96cb0d1dd4e, "getPackages()"))
		if (jexc != 0) {
			return 0
		}
	}
	return NameSpaceRequestParam__uget_nameSpaceVector(this)
	return 0
	return 0
}
func NameSpaceRequestParam__m_getPackageProperties_1__pI(this int64, p_packageIndex int64) int64 {
	var l_packageIndex int64 = p_packageIndex
	_ = l_packageIndex
	var l_packagePropertiesHashMap int64 = jm_get_1__hS(NameSpaceRequestParam__uget_nameSpacePropertiesHashMap(this), jr_strOfLong(l_packageIndex))
	_ = l_packagePropertiesHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_packagePropertiesHashMap == 0))) {
		l_packagePropertiesHashMap = jm_createHashMap_0(StdUtil__s_getInstance_0())
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_d272944a5ae2, "Package Properties: "), jm_toString_0(l_packagePropertiesHashMap)), this, jr_literal(&jls_e22ebc30ac8a, "getPackagesProperties()"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_packagePropertiesHashMap
	return 0
	return 0
}
func NameSpaceRequestParam__m_getValue_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_literal(&jls_312be358f4e7, "\x0aValue: "), NameSpaceRequestParam__uget_value(this)), this, jr_literal(&jls_4d953a26bd5c, "getValue()"))
		if (jexc != 0) {
			return 0
		}
	}
	return NameSpaceRequestParam__uget_value(this)
	return 0
	return 0
}
func NameSpaceRequestParam__m_generatePackagePropertiesHashMap_1__pS(this int64, p_properties int64) int64 {
	var l_properties int64 = p_properties
	_ = l_properties
	var l_propertiesTokenizer int64 = Tokenizer__new_1(NameSpaceRequestParamData__sget_PROPERTIESSEPARATOR())
	_ = l_propertiesTokenizer
	if (jexc != 0) {
		return 0
	}
	var l_packagePropertiesHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_packagePropertiesHashMap
	if (jexc != 0) {
		return 0
	}
	var l_propertyVector int64 = jm_getTokensFromString_2__hSO(l_propertiesTokenizer, l_properties, BasicArrayListD__new_0())
	_ = l_propertyVector
	if (jexc != 0) {
		return 0
	}
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_propertyTokenizer int64 = Tokenizer__new_1(jgetf_EQUALS(HtmlNameMathData__s_getInstance_0()))
	_ = l_propertyTokenizer
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = 0
	_ = l_index
	var l_size int64 = jm_size_0(l_propertyVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	for jt(jb((l_index < l_size))) {
		var l_property int64 = jm_get_1__hI(l_propertyVector, l_index)
		_ = l_property
		if (jexc != 0) {
			break
		}
		jm_clear_0(l_list)
		if (jexc != 0) {
			break
		}
		var l_propertyNameValueVector int64 = jm_getTokensFromString_2__hSO(l_propertyTokenizer, l_property, l_list)
		_ = l_propertyNameValueVector
		if (jexc != 0) {
			break
		}
		var l_index2 int64 = 0
		_ = l_index2
		for jt(jb((l_index2 < jm_size_0(l_propertyNameValueVector)))) {
			var l_propertyName int64 = jm_get_1__hI(l_propertyNameValueVector, jr_postinc(&l_index2))
			_ = l_propertyName
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_size_0(l_propertyNameValueVector) > 1))) {
				var l_propertyValue int64 = jm_get_1__hI(l_propertyNameValueVector, jr_postinc(&l_index2))
				_ = l_propertyValue
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParam__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_f3af8562f14b, "\x0aProperty Name: "), l_propertyName), jr_literal(&jls_8095972297dc, "\x0aProperty Value: ")), l_propertyValue), this, jr_literal(&jls_efcf4ec68cc1, "generatePackagePropertiesHashMap()"))
					if (jexc != 0) {
						break
					}
				}
				jm_put_2__hSS(l_packagePropertiesHashMap, l_propertyName, l_propertyValue)
				if (jexc != 0) {
					break
				}
			} else {
				jm_put_2__hSS(l_packagePropertiesHashMap, l_propertyName, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_packagePropertiesHashMap
	return 0
	return 0
}
var jls_7522956b7785 int64 = 0
var jls_5607c21e4754 int64 = 0
var jls_4d810f35ce1c int64 = 0
var jls_f628dad91c5a int64 = 0
var jls_93cb758d76c5 int64 = 0
var jls_3f560ba25661 int64 = 0
var jls_a96cb0d1dd4e int64 = 0
var jls_d272944a5ae2 int64 = 0
var jls_e22ebc30ac8a int64 = 0
var jls_312be358f4e7 int64 = 0
var jls_4d953a26bd5c int64 = 0
var jls_f3af8562f14b int64 = 0
var jls_8095972297dc int64 = 0
var jls_efcf4ec68cc1 int64 = 0

