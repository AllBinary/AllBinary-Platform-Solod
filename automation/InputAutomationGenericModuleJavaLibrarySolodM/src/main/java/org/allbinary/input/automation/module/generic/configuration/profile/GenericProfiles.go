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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile
// jclass GenericProfiles extends Object implements DomNodeInterface DomDocumentMappingInterface
// jfield GenericProfiles logUtil hashMap profilesDefaultListModelHelper fileName
var GenericProfiles__sinit int64 = 0
var GenericProfiles__sv_DEFAULT_PROFILES_PATH int64 = 0
func GenericProfiles__sget_DEFAULT_PROFILES_PATH() int64 {
	GenericProfiles__clinit()
	return GenericProfiles__sv_DEFAULT_PROFILES_PATH
	return 0
}
func GenericProfiles__sset_DEFAULT_PROFILES_PATH(v int64) int64 {
	GenericProfiles__clinit()
	GenericProfiles__sv_DEFAULT_PROFILES_PATH = v
	return v
	return 0
}
var GenericProfiles__sv_DEFAULT_PROFILE_ACTIONS_PATH int64 = 0
func GenericProfiles__sget_DEFAULT_PROFILE_ACTIONS_PATH() int64 {
	GenericProfiles__clinit()
	return GenericProfiles__sv_DEFAULT_PROFILE_ACTIONS_PATH
	return 0
}
func GenericProfiles__sset_DEFAULT_PROFILE_ACTIONS_PATH(v int64) int64 {
	GenericProfiles__clinit()
	GenericProfiles__sv_DEFAULT_PROFILE_ACTIONS_PATH = v
	return v
	return 0
}
var GenericProfiles__sv_DEFAULT_FILE int64 = 0
func GenericProfiles__sget_DEFAULT_FILE() int64 {
	GenericProfiles__clinit()
	return GenericProfiles__sv_DEFAULT_FILE
	return 0
}
func GenericProfiles__sset_DEFAULT_FILE(v int64) int64 {
	GenericProfiles__clinit()
	GenericProfiles__sv_DEFAULT_FILE = v
	return v
	return 0
}
func GenericProfiles__clinit() int64 {
	if (GenericProfiles__sinit != 0) {
		return 0
	}
	GenericProfiles__sinit = 1
	Object__clinit()
	GenericProfiles__sv_DEFAULT_PROFILES_PATH = jr_literal(&jls_2a9be6a2b52e, "./modules/configs/profiles/")
	GenericProfiles__sv_DEFAULT_PROFILE_ACTIONS_PATH = jr_concat(GenericProfiles__sget_DEFAULT_PROFILES_PATH(), jr_literal(&jls_86581482b06e, "actions/"))
	GenericProfiles__sv_DEFAULT_FILE = jr_concat(GenericProfiles__sget_DEFAULT_PROFILES_PATH(), jr_literal(&jls_91b5fd4c09c0, "profiles.xml"))
	return 0
	return 0
}
func GenericProfiles__initFields(this int64) int64 {
	GenericProfiles__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfiles__init_1(this int64, p_fileName int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfiles__initFields(this)
	GenericProfiles__uset_fileName(this, l_fileName)
	GenericProfiles__uset_profilesDefaultListModelHelper(this, DefaultListModelHelper__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfiles__uset_hashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFile_0(File__new_1(l_fileName))) {
		var l_bytes int64 = jr_newArray(100000)
		_ = l_bytes
		if (jexc != 0) {
			return 0
		}
		var l_idFile int64 = FileInputStream__new_1(l_fileName)
		_ = l_idFile
		if (jexc != 0) {
			return 0
		}
		var l_length int64 = jm_read_1__hA(l_idFile, l_bytes)
		_ = l_length
		if (jexc != 0) {
			return 0
		}
		var l_data int64 = jr_newString1(l_bytes)
		_ = l_data
		if (jexc != 0) {
			return 0
		}
		var l_endIndex int64 = String__m_lastIndexOfChar_1(l_data, 62)
		_ = l_endIndex
		if (jexc != 0) {
			return 0
		}
		var l_document int64 = DomDocumentHelper__s_create_1__hS(jm_substring_2__hII(l_data, 0, ji((l_endIndex + 1))))
		_ = l_document
		if (jexc != 0) {
			return 0
		}
		var l_nodeList int64 = jm_getElementsByTagName_1__hS(l_document, GenericProfilesData__sget_NAME())
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(GenericProfiles__uget_logUtil(this), jr_concat(jr_literal(&jls_413be72f6052, "Number Of Profiles Specified: "), jr_strOf(jm_getLength_0(l_nodeList))), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_nodeList != 0))) {
			jm_initProfiles_1__hU(this, jm_item_1__hI(l_nodeList, 0))
			if (jexc != 0) {
				return 0
			}
		} else {
			jthrow(Exception__new_1(jr_concat(GenericProfileActionData__sget_NAME(), jr_literal(&jls_da9c99d87c6e, " Name Node Node Children"))))
			if (jexc != 0) {
				return 0
			}
		}
		jm_putF_3__hSOS(GenericProfiles__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_d9fae3519bc3, "Loaded: "), jr_strOfLong(jm_size_0(GenericProfiles__uget_hashMap(this)))), jr_literal(&jls_8755308c35cd, " Configuration Profile Actions")), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(GenericProfiles__uget_logUtil(this), jr_concat(jr_literal(&jls_70ca15a92b14, "No Generic Profile: "), l_fileName), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_initDefaultModelList_0(jm_getDefaultListModelHelper_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfiles__new_1(p_fileName int64) int64 {
	GenericProfiles__clinit()
	var this int64 = jnew(jcid_GenericProfiles, jsize_GenericProfiles)
	_ = this
	GenericProfiles__init_1(this, p_fileName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfiles__m_initProfiles_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71762 bool = true
		_ = jfirst_N71762
		for {
			if (!jfirst_N71762) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71762 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_profileNameNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_profileNameNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_profileNameNode), GenericProfileData__sget_NAME()) == 0))) {
				var l_genericProfile int64 = GenericProfile__new_1(l_profileNameNode)
				_ = l_genericProfile
				if (jexc != 0) {
					break
				}
				jm_put_2__hSO(GenericProfiles__uget_hashMap(this), jm_getName_0(l_genericProfile), l_genericProfile)
				if (jexc != 0) {
					break
				}
				jm_add_1__hS(jm_getDefaultListModelHelper_0(this), jm_getName_0(l_genericProfile))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfiles__m_getDefaultListModelHelper_0(this int64) int64 {
	return GenericProfiles__uget_profilesDefaultListModelHelper(this)
	return 0
	return 0
}
func GenericProfiles__m_get_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_genericProfile int64 = jm_get_1__hS(GenericProfiles__uget_hashMap(this), l_name)
	_ = l_genericProfile
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_genericProfile == 0))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(GenericProfiles__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_70b6fbd3121b, "No Generic Profile Named: "), l_name), jr_literal(&jls_3a433025f5c7, " availability was: ")), jr_strOf(GenericProfiles__uget_hashMap(this))), this, jgetf_GET(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	return l_genericProfile
	return 0
	return 0
}
func GenericProfiles__m_add_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	jm_put_2__hSO(GenericProfiles__uget_hashMap(this), l_name, GenericProfile__new_1(l_name))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(jm_getDefaultListModelHelper_0(this), l_name)
	if (jexc != 0) {
		return 0
	}
	jm_initDefaultModelList_0(jm_getDefaultListModelHelper_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_save_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfiles__m_remove_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	jm_remove_1__hS(GenericProfiles__uget_hashMap(this), l_name)
	if (jexc != 0) {
		return 0
	}
	jm_remove_1__hS(jm_getDefaultListModelHelper_0(this), l_name)
	if (jexc != 0) {
		return 0
	}
	jm_initDefaultModelList_0(jm_getDefaultListModelHelper_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_save_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfiles__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfilesData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(GenericProfiles__uget_hashMap(this))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_set)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_nameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73066 bool = true
		_ = jfirst_N73066
		for {
			if (!jfirst_N73066) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73066 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_genericProfile int64 = jm_get_1__hO(GenericProfiles__uget_hashMap(this), jr_aget(l_nameArray, l_index))
			_ = l_genericProfile
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_genericProfile, l_document))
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
func GenericProfiles__m_toXmlDoc_0(this int64) int64 {
	var l_document int64 = DomDocumentHelper__s_create_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_document, l_node)
	if (jexc != 0) {
		return 0
	}
	return l_document
	return 0
	return 0
}
func GenericProfiles__m_save_0(this int64) int64 {
	var l_idFile int64 = FileOutputStream__new_1(GenericProfiles__uget_fileName(this))
	_ = l_idFile
	if (jexc != 0) {
		return 0
	}
	var l_idOutData int64 = DataOutputStream__new_1(l_idFile)
	_ = l_idOutData
	if (jexc != 0) {
		return 0
	}
	var l_documentString int64 = XmlDocumentHelper__s_toString_1__hO(jm_toXmlDoc_0(this))
	_ = l_documentString
	if (jexc != 0) {
		return 0
	}
	jm_writeBytes_1__hS(l_idOutData, l_documentString)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2a9be6a2b52e int64 = 0
var jls_86581482b06e int64 = 0
var jls_91b5fd4c09c0 int64 = 0
var jls_413be72f6052 int64 = 0
var jls_18fbfd60a5a5 int64 = 0
var jls_da9c99d87c6e int64 = 0
var jls_d9fae3519bc3 int64 = 0
var jls_8755308c35cd int64 = 0
var jls_70ca15a92b14 int64 = 0
var jls_70b6fbd3121b int64 = 0
var jls_3a433025f5c7 int64 = 0

