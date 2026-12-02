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
// jpackage org.allbinary.business.installer
// jclass InitializeCloud extends Object
// jfield InitializeCloud logUtil
var InitializeCloud__sinit int64 = 0
var InitializeCloud__sv_CLOUD int64 = 0
func InitializeCloud__sget_CLOUD() int64 {
	InitializeCloud__clinit()
	return InitializeCloud__sv_CLOUD
	return 0
}
func InitializeCloud__sset_CLOUD(v int64) int64 {
	InitializeCloud__clinit()
	InitializeCloud__sv_CLOUD = v
	return v
	return 0
}
var InitializeCloud__sv_CLOUD_UPDATE int64 = 0
func InitializeCloud__sget_CLOUD_UPDATE() int64 {
	InitializeCloud__clinit()
	return InitializeCloud__sv_CLOUD_UPDATE
	return 0
}
func InitializeCloud__sset_CLOUD_UPDATE(v int64) int64 {
	InitializeCloud__clinit()
	InitializeCloud__sv_CLOUD_UPDATE = v
	return v
	return 0
}
func InitializeCloud__clinit() int64 {
	if (InitializeCloud__sinit != 0) {
		return 0
	}
	InitializeCloud__sinit = 1
	Object__clinit()
	InitializeCloud__sv_CLOUD = jr_literal(&jls_4f0401ab6bb7, "cloud/")
	InitializeCloud__sv_CLOUD_UPDATE = jr_literal(&jls_1e243c90f999, "cloudupdate/")
	return 0
	return 0
}
func InitializeCloud__initFields(this int64) int64 {
	InitializeCloud__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializeCloud__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitializeCloud__initFields(this)
	return 0
	return 0
}
func InitializeCloud__new_0() int64 {
	InitializeCloud__clinit()
	var this int64 = jnew(jcid_InitializeCloud, jsize_InitializeCloud)
	_ = this
	InitializeCloud__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitializeCloud__m_initialize_5__pSZZII(this int64, p_cloud int64, p_overwriteNewer int64, p_overwriteAll int64, p_current int64, p_total int64) int64 {
	var l_cloud int64 = p_cloud
	_ = l_cloud
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	for {
		if jt(jm_isType_1__hS(AbIOSystem__s_getInstance_0(), jr_literal(&jls_7de543aaea5d, "com.vobject.appengine.java.io"))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_cloud)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_DATA_PATH(PATH_GLOBALS__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			var l_path int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			_ = l_path
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
			if (jexc != 0) {
				break
			}
			var l_realPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			_ = l_realPath
			if (jexc != 0) {
				break
			}
			var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_path)
			_ = l_file
			if (jexc != 0) {
				break
			}
			var l_fileBasicArrayList int64 = jm_search_2__hOZ(Directory__s_getInstance_0(), l_file, 1)
			_ = l_fileBasicArrayList
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_fileBasicArrayList)
			_ = l_size
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e8ca16a865c8, "Searched: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toFileSystemString_0(l_path))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbdd49793f37, " BasicArrayList: "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, l_size)
			if (jexc != 0) {
				break
			}
			var l_portion int64 = ji((jidiv(l_size, l_total) + 1))
			_ = l_portion
			var l_start int64 = ji((l_portion * l_current))
			_ = l_start
			var l_end int64 = ji((l_start + l_portion))
			_ = l_end
			if jt(jb((l_end > l_size))) {
				l_end = l_size
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a164424b4c0e, " Section: "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, l_start)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_75f9d7be4fc1, " - "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, l_end)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(InitializeCloud__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_2063adf338c9, "initialize()"))
			if (jexc != 0) {
				break
			}
			var l_nextFile int64 = 0
			_ = l_nextFile
			{
				var l_index int64 = l_start
				_ = l_index
				var jfirst_N71550 bool = true
				_ = jfirst_N71550
				for {
					if (!jfirst_N71550) {
						l_index = ji((l_index + 1))
					}
					jfirst_N71550 = false
					if (!jt(jb((l_index < l_end)))) {
						break
					}
					l_nextFile = jm_get_1__hI(l_fileBasicArrayList, l_index)
					if (jexc != 0) {
						break
					}
					if jt(jm_isDirectory_0(l_nextFile)) {
					} else {
						jm_copyToCloud_6__hOOOSZZ(FileUtil__s_getInstance_0(), l_nextFile, l_path, l_realPath, l_cloud, l_overwriteNewer, l_overwriteAll)
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(InitializeCloud__uget_logUtil(this), jr_literal(&jls_1aaccf9e74de, "Copied Files To Cloud"), this, jr_literal(&jls_2063adf338c9, "initialize()"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InitializeCloud__uget_logUtil(this), jr_literal(&jls_d1d7bbd2a5a3, "Unable to copy installer files into cloud"), this, jr_literal(&jls_2063adf338c9, "initialize()"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_4f0401ab6bb7 int64 = 0
var jls_1e243c90f999 int64 = 0
var jls_7de543aaea5d int64 = 0
var jls_e8ca16a865c8 int64 = 0
var jls_bbdd49793f37 int64 = 0
var jls_a164424b4c0e int64 = 0
var jls_75f9d7be4fc1 int64 = 0
var jls_2063adf338c9 int64 = 0
var jls_1aaccf9e74de int64 = 0
var jls_d1d7bbd2a5a3 int64 = 0

