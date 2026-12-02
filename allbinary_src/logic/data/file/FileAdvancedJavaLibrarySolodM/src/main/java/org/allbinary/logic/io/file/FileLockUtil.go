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
// jpackage org.allbinary.logic.io.file
// jclass FileLockUtil extends Object
// jfield FileLockUtil logUtil
var FileLockUtil__sinit int64 = 0
var FileLockUtil__sv_instance int64 = 0
func FileLockUtil__sget_instance() int64 {
	FileLockUtil__clinit()
	return FileLockUtil__sv_instance
	return 0
}
func FileLockUtil__sset_instance(v int64) int64 {
	FileLockUtil__clinit()
	FileLockUtil__sv_instance = v
	return v
	return 0
}
func FileLockUtil__clinit() int64 {
	if (FileLockUtil__sinit != 0) {
		return 0
	}
	FileLockUtil__sinit = 1
	Object__clinit()
	FileLockUtil__sv_instance = FileLockUtil__new_0()
	return 0
	return 0
}
func FileLockUtil__initFields(this int64) int64 {
	FileLockUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileLockUtil__s_getInstance_0() int64 {
	FileLockUtil__clinit()
	return FileLockUtil__sget_instance()
	return 0
	return 0
}
func FileLockUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileLockUtil__initFields(this)
	return 0
	return 0
}
func FileLockUtil__new_0() int64 {
	FileLockUtil__clinit()
	var this int64 = jnew(jcid_FileLockUtil, jsize_FileLockUtil)
	_ = this
	FileLockUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileLockUtil__m_getAll_2__pOZ(this int64, p_vector int64, p_isReturnOnFailure int64) int64 {
	var l_vector int64 = p_vector
	_ = l_vector
	var l_isReturnOnFailure int64 = p_isReturnOnFailure
	_ = l_isReturnOnFailure
	var l_fileLockVector int64 = BasicArrayListD__new_0()
	_ = l_fileLockVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69532 bool = true
		_ = jfirst_N69532
		for {
			if (!jfirst_N69532) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69532 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_file int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_file
			if (jexc != 0) {
				break
			}
			var l_fileLock int64 = jm_getLock_1__hO(this, l_file)
			_ = l_fileLock
			if (jexc != 0) {
				break
			}
			if jt(jb((l_fileLock != 0))) {
				jm_putF_3__hSOS(FileLockUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_85d69c7fa6f9, "File Lock Obtained: "), jm_getAbsolutePath_0(l_file)), this, jr_literal(&jls_edfc4cafb1ed, "getAll"))
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(l_fileLockVector, l_fileLock)
				if (jexc != 0) {
					break
				}
			} else if jt(l_isReturnOnFailure) {
				jm_putF_3__hSOS(FileLockUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_927d485baab2, "Total Locks Obtained: "), jr_strOfLong(jm_size_0(l_fileLockVector))), this, jr_literal(&jls_edfc4cafb1ed, "getAll"))
				if (jexc != 0) {
					break
				}
				return l_fileLockVector
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(FileLockUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_927d485baab2, "Total Locks Obtained: "), jr_strOfLong(jm_size_0(l_fileLockVector))), this, jr_literal(&jls_edfc4cafb1ed, "getAll"))
	if (jexc != 0) {
		return 0
	}
	return l_fileLockVector
	return 0
	return 0
}
func FileLockUtil__m_getAllPossible_1__pO(this int64, p_vector int64) int64 {
	var l_vector int64 = p_vector
	_ = l_vector
	return jm_getAll_2__hOZ(this, l_vector, 0)
	return 0
	return 0
}
func FileLockUtil__m_getAllOrNone_1__pO(this int64, p_vector int64) int64 {
	var l_vector int64 = p_vector
	_ = l_vector
	var l_fileLockVector int64 = jm_getAll_2__hOZ(this, l_vector, 1)
	_ = l_fileLockVector
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(l_vector) != jm_size_0(l_fileLockVector)))) {
		return BasicArrayListD__new_0()
	} else {
		return l_fileLockVector
	}
	return 0
	return 0
}
func FileLockUtil__m_getLock_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	for {
		return jm_getLock_1__hU(this, AbFileOutputStream__s_createFromAbFileAppend_2__hOZ(l_file, 1))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(FileLockUtil__uget_logUtil(this), jr_literal(&jls_19090474471d, "Exception returns null"), this, jr_literal(&jls_9970921443c8, "getLock"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	{
		var jsave_N70358 int64 = jexc
		_ = jsave_N70358
		jexc = 0
		if (jexc == 0) {
			jexc = jsave_N70358
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileLockUtil__m_getLock_1__pO(this int64, p_fileOutputStream int64) int64 {
	var l_fileOutputStream int64 = p_fileOutputStream
	_ = l_fileOutputStream
	for {
		var l_fileLock int64 = jm_getLock_1__hU(this, jm_getChannel_0(l_fileOutputStream))
		_ = l_fileLock
		if (jexc != 0) {
			break
		}
		return l_fileLock
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(FileLockUtil__uget_logUtil(this), jr_literal(&jls_19090474471d, "Exception returns null"), this, jr_literal(&jls_9970921443c8, "getLock"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	{
		var jsave_N70565 int64 = jexc
		_ = jsave_N70565
		jexc = 0
		jm_putF_3__hSOS(FileLockUtil__uget_logUtil(this), jr_literal(&jls_ac3e98a0bb56, "Finally - Closing FileOutputStream"), this, jr_literal(&jls_9970921443c8, "getLock"))
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_fileOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N70565
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileLockUtil__m_getLock_1__pO(this int64, p_fileChannel int64) int64 {
	var l_fileChannel int64 = p_fileChannel
	_ = l_fileChannel
	for {
		var l_fileLock int64 = jm_tryLock_0(l_fileChannel)
		_ = l_fileLock
		if (jexc != 0) {
			break
		}
		return l_fileLock
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(FileLockUtil__uget_logUtil(this), jr_literal(&jls_19090474471d, "Exception returns null"), this, jr_literal(&jls_9970921443c8, "getLock"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	{
		var jsave_N70872 int64 = jexc
		_ = jsave_N70872
		jexc = 0
		jm_putF_3__hSOS(FileLockUtil__uget_logUtil(this), jr_literal(&jls_197018bfda40, "Finally - Closing FileChannel"), this, jr_literal(&jls_9970921443c8, "getLock"))
		if (jexc != 0) {
			return 0
		}
		jm_close_0(l_fileChannel)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N70872
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_85d69c7fa6f9 int64 = 0
var jls_edfc4cafb1ed int64 = 0
var jls_927d485baab2 int64 = 0
var jls_19090474471d int64 = 0
var jls_9970921443c8 int64 = 0
var jls_ac3e98a0bb56 int64 = 0
var jls_197018bfda40 int64 = 0

