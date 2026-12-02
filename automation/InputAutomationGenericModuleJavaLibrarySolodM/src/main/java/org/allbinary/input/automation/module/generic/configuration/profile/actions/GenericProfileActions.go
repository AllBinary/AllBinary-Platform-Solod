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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions
// jclass GenericProfileActions extends Object implements DomNodeInterface DomDocumentMappingInterface
// jfield GenericProfileActions logUtil commonFileStrings name genericProfileActionsJPanel actionsDefaultListModelHelper hashMap
var GenericProfileActions__sinit int64 = 0
var GenericProfileActions__sv_DEFAULT_PROFILE_ACTIONS_PATH int64 = 0
func GenericProfileActions__sget_DEFAULT_PROFILE_ACTIONS_PATH() int64 {
	GenericProfileActions__clinit()
	return GenericProfileActions__sv_DEFAULT_PROFILE_ACTIONS_PATH
	return 0
}
func GenericProfileActions__sset_DEFAULT_PROFILE_ACTIONS_PATH(v int64) int64 {
	GenericProfileActions__clinit()
	GenericProfileActions__sv_DEFAULT_PROFILE_ACTIONS_PATH = v
	return v
	return 0
}
func GenericProfileActions__clinit() int64 {
	if (GenericProfileActions__sinit != 0) {
		return 0
	}
	GenericProfileActions__sinit = 1
	Object__clinit()
	GenericProfileActions__sv_DEFAULT_PROFILE_ACTIONS_PATH = jr_concat(GenericProfiles__sget_DEFAULT_PROFILES_PATH(), jr_literal(&jls_86581482b06e, "actions/"))
	return 0
	return 0
}
func GenericProfileActions__initFields(this int64) int64 {
	GenericProfileActions__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActions__uset_commonFileStrings(this, CommonDataFileStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__init_2(this int64, p_genericProfileActionsJPanel int64, p_name int64) int64 {
	var l_genericProfileActionsJPanel int64 = p_genericProfileActionsJPanel
	_ = l_genericProfileActionsJPanel
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActions__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_genericProfileActionsJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_load_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__new_2(p_genericProfileActionsJPanel int64, p_name int64) int64 {
	GenericProfileActions__clinit()
	var this int64 = jnew(jcid_GenericProfileActions, jsize_GenericProfileActions)
	_ = this
	GenericProfileActions__init_2(this, p_genericProfileActionsJPanel, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActions__init_3(this int64, p_genericProfileActionsJPanel int64, p_abPath int64, p_name int64) int64 {
	var l_genericProfileActionsJPanel int64 = p_genericProfileActionsJPanel
	_ = l_genericProfileActionsJPanel
	var l_abPath int64 = p_abPath
	_ = l_abPath
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActions__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_genericProfileActionsJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_load_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__new_3(p_genericProfileActionsJPanel int64, p_abPath int64, p_name int64) int64 {
	GenericProfileActions__clinit()
	var this int64 = jnew(jcid_GenericProfileActions, jsize_GenericProfileActions)
	_ = this
	GenericProfileActions__init_3(this, p_genericProfileActionsJPanel, p_abPath, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActions__init_b_3(this int64, p_genericProfileActionsJPanel int64, p_fileInputStream int64, p_name int64) int64 {
	var l_genericProfileActionsJPanel int64 = p_genericProfileActionsJPanel
	_ = l_genericProfileActionsJPanel
	var l_fileInputStream int64 = p_fileInputStream
	_ = l_fileInputStream
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActions__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_genericProfileActionsJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_fileInit_1__hO(this, l_fileInputStream)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__new_b_3(p_genericProfileActionsJPanel int64, p_fileInputStream int64, p_name int64) int64 {
	GenericProfileActions__clinit()
	var this int64 = jnew(jcid_GenericProfileActions, jsize_GenericProfileActions)
	_ = this
	GenericProfileActions__init_b_3(this, p_genericProfileActionsJPanel, p_fileInputStream, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActions__m_init_1__pO(this int64, p_genericProfileActionsJPanel int64) int64 {
	var l_genericProfileActionsJPanel int64 = p_genericProfileActionsJPanel
	_ = l_genericProfileActionsJPanel
	jm_setGenericProfileActionsJPanel_1__hO(this, l_genericProfileActionsJPanel)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActions__uset_actionsDefaultListModelHelper(this, DefaultListModelHelper__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setHashMap_1__hO(this, HashMap__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__m_save_0(this int64) int64 {
	var l_idFile int64 = FileOutputStream__new_1(jr_concat(jr_concat(GenericProfileActions__sget_DEFAULT_PROFILE_ACTIONS_PATH(), GenericProfileActions__u_getName_0(this)), jgetf__XML(GenericProfileActions__uget_commonFileStrings(this))))
	_ = l_idFile
	if (jexc != 0) {
		return 0
	}
	var l_idOutData int64 = DataOutputStream__new_1(l_idFile)
	_ = l_idOutData
	if (jexc != 0) {
		return 0
	}
	jm_writeBytes_1__hS(l_idOutData, XmlDocumentHelper__s_toString_1__hO(jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__m_getFile_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_fileName int64 = jr_concat(jr_concat(GenericProfileActions__uget_DEFAULT_PROFILE_ACTIONS_PATH(this), l_name), jgetf__XML(GenericProfileActions__uget_commonFileStrings(this)))
	_ = l_fileName
	return File__new_1(l_fileName)
	return 0
	return 0
}
func GenericProfileActions__m_load_0(this int64) int64 {
	var l_file int64 = jm_getFile_1__hS(this, GenericProfileActions__u_getName_0(this))
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFile_0(l_file)) {
		var l_idFile int64 = FileInputStream__new_1(l_file)
		_ = l_idFile
		if (jexc != 0) {
			return 0
		}
		jm_fileInit_1__hO(this, l_idFile)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(GenericProfileActions__uget_logUtil(this), jr_concat(jr_literal(&jls_ee1e4bd256c4, "No Profile: "), jr_strOf(jm_getAbsolutePath_0(l_file))), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericProfileActions__m_fileInit_1__pO(this int64, p_fileInputStream int64) int64 {
	var l_fileInputStream int64 = p_fileInputStream
	_ = l_fileInputStream
	var l_bytes int64 = jr_newArray(100000)
	_ = l_bytes
	if (jexc != 0) {
		return 0
	}
	var l_length int64 = jm_read_1__hA(l_fileInputStream, l_bytes)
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
	var l_nameNodeList int64 = jm_getElementsByTagName_1__hS(l_document, GenericProfileActionsData__sget_NAME())
	_ = l_nameNodeList
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileActions__uget_logUtil(this), jr_concat(jr_literal(&jls_413be72f6052, "Number Of Profiles Specified: "), jr_strOf(jm_getLength_0(l_nameNodeList))), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74138 bool = true
		_ = jfirst_N74138
		for {
			if (!jfirst_N74138) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74138 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nameNodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nameNodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			var l_nodeList int64 = jm_getChildNodes_0(l_node)
			_ = l_nodeList
			if (jexc != 0) {
				break
			}
			if jt(jb((l_nodeList != 0))) {
				jm_initActions_1__hO(this, l_nodeList)
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(GenericProfileActionData__sget_NAME(), jr_literal(&jls_da9c99d87c6e, " Name Node Node Children"))))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileActions__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_d9fae3519bc3, "Loaded: "), jr_strOfLong(jm_size_0(jm_getHashMap_0(this)))), jr_literal(&jls_b63868b8304b, " Configuration Profile Action(s)")), this, jr_literal(&jls_18fbfd60a5a5, "Contructor"))
	if (jexc != 0) {
		return 0
	}
	jm_initDefaultModelList_0(jm_getDefaultListModelHelper_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActions__m_initActions_1__pO(this int64, p_nodeList int64) int64 {
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74570 bool = true
		_ = jfirst_N74570
		for {
			if (!jfirst_N74570) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74570 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_actionNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_actionNode
			if (jexc != 0) {
				break
			}
			if jt(jb((l_actionNode != 0))) {
				var l_genericConfigurationProfileAction int64 = GenericProfileAction__new_2(jm_getGenericProfileActionJPanel_0(jm_getGenericProfileActionsJPanel_0(this)), l_actionNode)
				_ = l_genericConfigurationProfileAction
				if (jexc != 0) {
					break
				}
				jm_put_2__hSO(jm_getHashMap_0(this), jm_getName_0(l_genericConfigurationProfileAction), l_genericConfigurationProfileAction)
				if (jexc != 0) {
					break
				}
				jm_add_1__hS(jm_getDefaultListModelHelper_0(this), jm_getName_0(l_genericConfigurationProfileAction))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(GenericProfileActionData__sget_NAME(), jr_literal(&jls_f3fc30f5e6cf, " Node Null"))))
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
func GenericProfileActions__m_getDefaultListModelHelper_0(this int64) int64 {
	return GenericProfileActions__uget_actionsDefaultListModelHelper(this)
	return 0
	return 0
}
func GenericProfileActions__m_getAction_1__pS(this int64, p_string int64) int64 {
	var l_string int64 = p_string
	_ = l_string
	return jm_get_1__hS(jm_getHashMap_0(this), l_string)
	return 0
	return 0
}
func GenericProfileActions__m_add_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_genericProfileAction int64 = GenericProfileAction__new_1(l_name)
	_ = l_genericProfileAction
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(jm_getHashMap_0(this), jm_getName_0(l_genericProfileAction), l_genericProfileAction)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(jm_getDefaultListModelHelper_0(this), jm_getName_0(l_genericProfileAction))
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
func GenericProfileActions__m_remove_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	jm_remove_1__hS(jm_getHashMap_0(this), l_name)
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
func GenericProfileActions__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileActions__uget_logUtil(this), jr_concat(jr_literal(&jls_db1fb5379553, "HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func GenericProfileActions__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, GenericProfileActionsData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(jm_getHashMap_0(this))
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_actionNameArray int64 = jm_toArray_0(l_set)
	_ = l_actionNameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_actionNameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75904 bool = true
		_ = jfirst_N75904
		for {
			if (!jfirst_N75904) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75904 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextActionName int64 = jr_aget(l_actionNameArray, l_index)
			_ = l_nextActionName
			if (jexc != 0) {
				break
			}
			var l_nextGenericProfileAction int64 = jm_getAction_1__hS(this, l_nextActionName)
			_ = l_nextGenericProfileAction
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_nextGenericProfileAction, l_document))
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
func GenericProfileActions__m_toXmlDoc_0(this int64) int64 {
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
func GenericProfileActions__m_getGenericProfileActionsJPanel_0(this int64) int64 {
	return GenericProfileActions__uget_genericProfileActionsJPanel(this)
	return 0
	return 0
}
func GenericProfileActions__m_setGenericProfileActionsJPanel_1__pO(this int64, p_genericProfileActionsJPanel int64) int64 {
	var l_genericProfileActionsJPanel int64 = p_genericProfileActionsJPanel
	_ = l_genericProfileActionsJPanel
	GenericProfileActions__uset_genericProfileActionsJPanel(this, l_genericProfileActionsJPanel)
	return 0
	return 0
}
func GenericProfileActions__m_getHashMap_0(this int64) int64 {
	return GenericProfileActions__uget_hashMap(this)
	return 0
	return 0
}
func GenericProfileActions__m_setHashMap_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	GenericProfileActions__uset_hashMap(this, l_hashMap)
	return 0
	return 0
}
func GenericProfileActions__m_getName_0(this int64) int64 {
	return GenericProfileActions__uget_name(this)
	return 0
	return 0
}
func GenericProfileActions__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	GenericProfileActions__uset_name(this, l_name)
	return 0
	return 0
}
var jls_86581482b06e int64 = 0
var jls_ee1e4bd256c4 int64 = 0
var jls_18fbfd60a5a5 int64 = 0
var jls_413be72f6052 int64 = 0
var jls_da9c99d87c6e int64 = 0
var jls_d9fae3519bc3 int64 = 0
var jls_b63868b8304b int64 = 0
var jls_f3fc30f5e6cf int64 = 0
var jls_db1fb5379553 int64 = 0
var jls_07ac7199ab67 int64 = 0

