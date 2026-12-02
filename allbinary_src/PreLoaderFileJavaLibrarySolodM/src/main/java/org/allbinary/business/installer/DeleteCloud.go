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
// jclass DeleteCloud extends Object
// jfield DeleteCloud logUtil
var DeleteCloud__sinit int64 = 0
func DeleteCloud__clinit() int64 {
	if (DeleteCloud__sinit != 0) {
		return 0
	}
	DeleteCloud__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DeleteCloud__initFields(this int64) int64 {
	DeleteCloud__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DeleteCloud__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DeleteCloud__initFields(this)
	return 0
	return 0
}
func DeleteCloud__new_0() int64 {
	DeleteCloud__clinit()
	var this int64 = jnew(jcid_DeleteCloud, jsize_DeleteCloud)
	_ = this
	DeleteCloud__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DeleteCloud__m_delete_3__pSII(this int64, p_prePath int64, p_current int64, p_total int64) int64 {
	var l_prePath int64 = p_prePath
	_ = l_prePath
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
			jm_append_1__hS(l_stringBuffer, l_prePath)
			if (jexc != 0) {
				break
			}
			var l_path int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			_ = l_path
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
			jm_putF_3__hSOS(DeleteCloud__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_2063adf338c9, "initialize()"))
			if (jexc != 0) {
				break
			}
			var l_nextFile int64 = 0
			_ = l_nextFile
			{
				var l_index int64 = l_start
				_ = l_index
				var jfirst_N70285 bool = true
				_ = jfirst_N70285
				for {
					if (!jfirst_N70285) {
						l_index = ji((l_index + 1))
					}
					jfirst_N70285 = false
					if (!jt(jb((l_index < l_end)))) {
						break
					}
					l_nextFile = jm_get_1__hI(l_fileBasicArrayList, l_index)
					if (jexc != 0) {
						break
					}
					for {
						if jt(jb((jm_indexOf_1__hS(jm_getPath_0(l_nextFile), jgetf_FILE(FileUploadData__s_getInstance_0())) < 0))) {
							jm_delete_0(l_nextFile)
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
					}
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(DeleteCloud__uget_logUtil(this), jr_literal(&jls_eb348c79c1b8, "Deleted Files From Cloud"), this, jr_literal(&jls_2063adf338c9, "initialize()"))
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
		jm_put_4__hSOSU(DeleteCloud__uget_logUtil(this), jr_literal(&jls_d1d7bbd2a5a3, "Unable to copy installer files into cloud"), this, jr_literal(&jls_2063adf338c9, "initialize()"), l_e)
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
var jls_7de543aaea5d int64 = 0
var jls_e8ca16a865c8 int64 = 0
var jls_bbdd49793f37 int64 = 0
var jls_a164424b4c0e int64 = 0
var jls_75f9d7be4fc1 int64 = 0
var jls_2063adf338c9 int64 = 0
var jls_eb348c79c1b8 int64 = 0
var jls_d1d7bbd2a5a3 int64 = 0

