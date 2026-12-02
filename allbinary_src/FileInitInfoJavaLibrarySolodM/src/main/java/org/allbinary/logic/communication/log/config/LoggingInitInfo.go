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
// jpackage org.allbinary.logic.communication.log.config
// jclass LoggingInitInfo extends Object
var LoggingInitInfo__sinit int64 = 0
var LoggingInitInfo__sv_INITFILENAME int64 = 0
func LoggingInitInfo__sget_INITFILENAME() int64 {
	LoggingInitInfo__clinit()
	return LoggingInitInfo__sv_INITFILENAME
	return 0
}
func LoggingInitInfo__sset_INITFILENAME(v int64) int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__sv_INITFILENAME = v
	return v
	return 0
}
var LoggingInitInfo__sv_PACKAGE int64 = 0
func LoggingInitInfo__sget_PACKAGE() int64 {
	LoggingInitInfo__clinit()
	return LoggingInitInfo__sv_PACKAGE
	return 0
}
func LoggingInitInfo__sset_PACKAGE(v int64) int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__sv_PACKAGE = v
	return v
	return 0
}
var LoggingInitInfo__sv_logConfigInfoList int64 = 0
func LoggingInitInfo__sget_logConfigInfoList() int64 {
	LoggingInitInfo__clinit()
	return LoggingInitInfo__sv_logConfigInfoList
	return 0
}
func LoggingInitInfo__sset_logConfigInfoList(v int64) int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__sv_logConfigInfoList = v
	return v
	return 0
}
var LoggingInitInfo__sv_hasRead int64 = 0
func LoggingInitInfo__sget_hasRead() int64 {
	LoggingInitInfo__clinit()
	return LoggingInitInfo__sv_hasRead
	return 0
}
func LoggingInitInfo__sset_hasRead(v int64) int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__sv_hasRead = v
	return v
	return 0
}
func LoggingInitInfo__clinit() int64 {
	if (LoggingInitInfo__sinit != 0) {
		return 0
	}
	LoggingInitInfo__sinit = 1
	Object__clinit()
	LoggingInitInfo__sv_INITFILENAME = jr_literal(&jls_f4b2a1726344, "logConfig.xml")
	LoggingInitInfo__sv_PACKAGE = jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())
	LoggingInitInfo__sv_logConfigInfoList = 0
	LoggingInitInfo__sv_hasRead = 0
	return 0
	return 0
}
func LoggingInitInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func LoggingInitInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LoggingInitInfo__initFields(this)
	return 0
	return 0
}
func LoggingInitInfo__new_0() int64 {
	LoggingInitInfo__clinit()
	var this int64 = jnew(jcid_LoggingInitInfo, jsize_LoggingInitInfo)
	_ = this
	LoggingInitInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LoggingInitInfo__s_getDoc_0() int64 {
	LoggingInitInfo__clinit()
	var l_path int64 = jr_concat(URLGLOBALS__s_getWebappPath_0(), LoggingInitInfo__sget_PACKAGE())
	_ = l_path
	if (jexc != 0) {
		return 0
	}
	var l_FILEABPATH int64 = AbPath__new_2(l_path, LoggingInitInfo__uget_INITFILENAME(0))
	_ = l_FILEABPATH
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_FILEABPATH)
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = DomDocumentHelper__s_create_1__hO(AbFileLocalInputStream__new_1(l_file))
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	return l_document
	return 0
	return 0
}
func LoggingInitInfo__s_write_0() int64 {
	LoggingInitInfo__clinit()
	for {
		LoggingInitInfo__sset_hasRead(0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func LoggingInitInfo__s_read_0() int64 {
	LoggingInitInfo__clinit()
	for {
		var l_document int64 = LoggingInitInfo__s_getDoc_0()
		_ = l_document
		if (jexc != 0) {
			break
		}
		var l_logConfigsNodeList int64 = jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(LogConfigsData__s_getInstance_0()))
		_ = l_logConfigsNodeList
		if (jexc != 0) {
			break
		}
		var l_logConfigsNode int64 = jm_item_1__hI(l_logConfigsNodeList, 0)
		_ = l_logConfigsNode
		if (jexc != 0) {
			break
		}
		var l_logConfigNodeVector int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(LogConfigData__s_getInstance_0()), jm_getChildNodes_0(l_logConfigsNode))
		_ = l_logConfigNodeVector
		if (jexc != 0) {
			break
		}
		LoggingInitInfo__sset_logConfigInfoList(BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_logConfigNodeVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N71818 bool = true
			_ = jfirst_N71818
			for {
				if (!jfirst_N71818) {
					l_i = ji((l_i + 1))
				}
				jfirst_N71818 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_node int64 = jm_get_1__hI(l_logConfigNodeVector, l_i)
				_ = l_node
				if (jexc != 0) {
					break
				}
				var l_logConfigInfo int64 = LogConfig__new_1(l_node)
				_ = l_logConfigInfo
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(LoggingInitInfo__sget_logConfigInfoList(), l_logConfigInfo)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func LoggingInitInfo__s_setHasRead_1__pZ(p_value int64) int64 {
	LoggingInitInfo__clinit()
	var l_value int64 = p_value
	_ = l_value
	LoggingInitInfo__sset_hasRead(l_value)
	return 0
	return 0
}
func LoggingInitInfo__s_updateIfNeeded_0() int64 {
	LoggingInitInfo__clinit()
	if jt(jnot(LoggingInitInfo__sget_hasRead())) {
		LoggingInitInfo__s_read_0()
		if (jexc != 0) {
			return 0
		}
		LoggingInitInfo__sset_hasRead(1)
		if jt(jb((LoggingInitInfo__sget_logConfigInfoList() == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_c6945ab5c30c, "Read Failed")))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func LoggingInitInfo__m_isValid_0(this int64) int64 {
	for {
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	return 0
	return 0
}
func LoggingInitInfo__s_set_1__pO(p_logConfigInfoVector int64) int64 {
	LoggingInitInfo__clinit()
	var l_logConfigInfoVector int64 = p_logConfigInfoVector
	_ = l_logConfigInfoVector
	LoggingInitInfo__sset_logConfigInfoList(l_logConfigInfoVector)
	return 0
	return 0
}
func LoggingInitInfo__s_get_0() int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__s_updateIfNeeded_0()
	if (jexc != 0) {
		return 0
	}
	return LoggingInitInfo__sget_logConfigInfoList()
	return 0
	return 0
}
func LoggingInitInfo__s_getTypeNameList_0() int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__s_updateIfNeeded_0()
	if (jexc != 0) {
		return 0
	}
	var l_allLogTypeVector int64 = BasicArrayListD__new_0()
	_ = l_allLogTypeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(LoggingInitInfo__sget_logConfigInfoList())
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72777 bool = true
		_ = jfirst_N72777
		for {
			if (!jfirst_N72777) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72777 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_logConfigInfo int64 = jr_aget(jgetf_objectArray(LoggingInitInfo__sget_logConfigInfoList()), l_index)
			_ = l_logConfigInfo
			if (jexc != 0) {
				break
			}
			var l_logTypeVector int64 = jm_getTypeVector_0(l_logConfigInfo)
			_ = l_logTypeVector
			if (jexc != 0) {
				break
			}
			if jt(jm_isEnabled_0(l_logConfigInfo)) {
				jm_addAllList_1__hO(l_allLogTypeVector, l_logTypeVector)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_allLogTypeVector
	return 0
	return 0
}
func LoggingInitInfo__s_getTypeList_0() int64 {
	LoggingInitInfo__clinit()
	LoggingInitInfo__s_updateIfNeeded_0()
	if (jexc != 0) {
		return 0
	}
	var l_allLogTypeVector int64 = BasicArrayListD__new_0()
	_ = l_allLogTypeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(LoggingInitInfo__sget_logConfigInfoList())
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73211 bool = true
		_ = jfirst_N73211
		for {
			if (!jfirst_N73211) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73211 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_logConfigInfo int64 = jr_aget(jgetf_objectArray(LoggingInitInfo__sget_logConfigInfoList()), l_index)
			_ = l_logConfigInfo
			if (jexc != 0) {
				break
			}
			var l_logTypeVector int64 = jm_getTypeVector_0(l_logConfigInfo)
			_ = l_logTypeVector
			if (jexc != 0) {
				break
			}
			if jt(jm_isEnabled_0(l_logConfigInfo)) {
				jm_addAllList_1__hO(l_allLogTypeVector, l_logTypeVector)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_allLogTypeVector
	return 0
	return 0
}
func LoggingInitInfo__m_getNumberOfLogConfigs_0(this int64) int64 {
	return jm_size_0(LoggingInitInfo__sget_logConfigInfoList())
	return 0
	return 0
}
func LoggingInitInfo__m_toString_0(this int64) int64 {
	for {
		var l_document int64 = LoggingInitInfo__s_getDoc_0()
		_ = l_document
		if (jexc != 0) {
			break
		}
		return XmlDocumentHelper__s_toString_1__hO(l_document)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_literal(&jls_679348fd6db8, "Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f4b2a1726344 int64 = 0
var jls_c6945ab5c30c int64 = 0
var jls_679348fd6db8 int64 = 0

