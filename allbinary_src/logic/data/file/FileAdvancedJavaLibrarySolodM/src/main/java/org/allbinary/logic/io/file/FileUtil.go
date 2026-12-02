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
// jclass FileUtil extends Object
// jfield FileUtil logUtil directory logConfigTypeFactory commonStrings streamUtil WRITE_LABEL DATA_LABEL WRITE_METHOD
var FileUtil__sinit int64 = 0
var FileUtil__sv_instance int64 = 0
func FileUtil__sget_instance() int64 {
	FileUtil__clinit()
	return FileUtil__sv_instance
	return 0
}
func FileUtil__sset_instance(v int64) int64 {
	FileUtil__clinit()
	FileUtil__sv_instance = v
	return v
	return 0
}
func FileUtil__clinit() int64 {
	if (FileUtil__sinit != 0) {
		return 0
	}
	FileUtil__sinit = 1
	Object__clinit()
	FileUtil__sv_instance = FileUtil__new_0()
	return 0
	return 0
}
func FileUtil__initFields(this int64) int64 {
	FileUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_logConfigTypeFactory(this, LogConfigTypeFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_streamUtil(this, StreamUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_WRITE_LABEL(this, jr_literal(&jls_87f368d76003, "Write file: "))
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_DATA_LABEL(this, jr_literal(&jls_d6bb570536a0, " data: "))
	if (jexc != 0) {
		return 0
	}
	FileUtil__uset_WRITE_METHOD(this, jr_literal(&jls_7bdea6580762, "write"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__s_getInstance_0() int64 {
	FileUtil__clinit()
	return FileUtil__sget_instance()
	return 0
	return 0
}
func FileUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileUtil__initFields(this)
	return 0
	return 0
}
func FileUtil__new_0() int64 {
	FileUtil__clinit()
	var this int64 = jnew(jcid_FileUtil, jsize_FileUtil)
	_ = this
	FileUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileUtil__m_write_2__pOO(this int64, p_inputStream int64, p_file int64) int64 {
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	var l_file int64 = p_file
	_ = l_file
	var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_file)
	_ = l_dataOutputStream
	if (jexc != 0) {
		return 0
	}
	jm_write_2__hOO(this, l_inputStream, l_dataOutputStream)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_write_2__pOO(this int64, p_inputStream int64, p_dataOutputStream int64) int64 {
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	var l_dataOutputStream int64 = p_dataOutputStream
	_ = l_dataOutputStream
	for {
		l_dataOutputStream = jm_get_3__hOOA(StreamUtil__s_getInstance_0(), l_inputStream, l_dataOutputStream, jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N73292 int64 = jexc
		_ = jsave_N73292
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73292
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_write_3__pOOA(this int64, p_inputStream int64, p_dataOutputStream int64, p_buffer int64) int64 {
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	var l_dataOutputStream int64 = p_dataOutputStream
	_ = l_dataOutputStream
	var l_buffer int64 = p_buffer
	_ = l_buffer
	for {
		l_dataOutputStream = jm_get_3__hOOA(StreamUtil__s_getInstance_0(), l_inputStream, l_dataOutputStream, l_buffer)
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N73533 int64 = jexc
		_ = jsave_N73533
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73533
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_copy_2__pOO(this int64, p_dataInputStream int64, p_dataOutputStream int64) int64 {
	var l_dataInputStream int64 = p_dataInputStream
	_ = l_dataInputStream
	var l_dataOutputStream int64 = p_dataOutputStream
	_ = l_dataOutputStream
	for {
		l_dataOutputStream = jm_get_3__hOOA(StreamUtil__s_getInstance_0(), l_dataInputStream, l_dataOutputStream, jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N73781 int64 = jexc
		_ = jsave_N73781
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataInputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73781
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_fixPath_4__pOOOS(this int64, p_file int64, p_path int64, p_realPath int64, p_cloud int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_path int64 = p_path
	_ = l_path
	var l_realPath int64 = p_realPath
	_ = l_realPath
	var l_cloud int64 = p_cloud
	_ = l_cloud
	var l_beginIndex int64 = ji((jm_indexOf_1__hS(jm_getPath_0(l_file), l_cloud) + jm_length_0(l_cloud)))
	_ = l_beginIndex
	if (jexc != 0) {
		return 0
	}
	var l_endIndex int64 = jm_indexOf_1__hS(jm_getPath_0(l_file), jm_getName_0(l_file))
	_ = l_endIndex
	if (jexc != 0) {
		return 0
	}
	var l_fixedPathString int64 = jr_concat(jm_toFileSystemString_0(l_realPath), jm_substring_2__hII(jm_getPath_0(l_file), l_beginIndex, l_endIndex))
	_ = l_fixedPathString
	if (jexc != 0) {
		return 0
	}
	var l_fixedPath int64 = AbPath__new_2(l_fixedPathString, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_fixedPath
	if (jexc != 0) {
		return 0
	}
	jm_create_1__hO(FileUtil__uget_directory(this), l_fixedPath)
	if (jexc != 0) {
		return 0
	}
	var l_string int64 = jm_toFileSystemString_0(l_fixedPath)
	_ = l_string
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
		jm_putF_3__hSOS(FileUtil__uget_logUtil(this), l_string, this, jr_literal(&jls_a379b2c1aba6, "fixPath"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_outPath int64 = AbPath__new_2(l_string, jm_getName_0(l_file))
	_ = l_outPath
	if (jexc != 0) {
		return 0
	}
	return l_outPath
	return 0
	return 0
}
func FileUtil__m_copyToCloud_4__pOOOS(this int64, p_file int64, p_path int64, p_realPath int64, p_cloud int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_path int64 = p_path
	_ = l_path
	var l_realPath int64 = p_realPath
	_ = l_realPath
	var l_cloud int64 = p_cloud
	_ = l_cloud
	jm_copyToCloud_6__hOOOSZZ(this, l_file, l_path, l_realPath, l_cloud, 0, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_copyToCloud_6__pOOOSZZ(this int64, p_file int64, p_path int64, p_realPath int64, p_cloud int64, p_overwriteNewer int64, p_overwriteAll int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_path int64 = p_path
	_ = l_path
	var l_realPath int64 = p_realPath
	_ = l_realPath
	var l_cloud int64 = p_cloud
	_ = l_cloud
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	for {
		var l_outPath int64 = jm_fixPath_4__hOOOS(this, l_file, l_path, l_realPath, l_cloud)
		_ = l_outPath
		if (jexc != 0) {
			break
		}
		var l_outFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_outPath)
		_ = l_outFile
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_copyPrepare_4__hOOZZ(this, l_file, l_outFile, l_overwriteNewer, l_overwriteAll))) {
			return 0
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_afb246d5cc33, "Out File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_outFile))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_608967f40bbf, " In File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd515aef347c, " to cloud."))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_cc569ab41fa1, "copyToCloud"))
				if (jexc != 0) {
					break
				}
			}
		}
		var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_outFile)
		_ = l_dataOutputStream
		if (jexc != 0) {
			break
		}
		var l_fileInputStream int64 = AbFileLocalInputStream__new_1(l_file)
		_ = l_fileInputStream
		if (jexc != 0) {
			break
		}
		jm_copy_2__hOO(this, l_fileInputStream, l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILEERROR(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_997306b07572, "Error Copying File File: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_file))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd515aef347c, " to cloud."))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_cc569ab41fa1, "copyToCloud"), l_e)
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
func FileUtil__m_copyToCloud_2__pOO(this int64, p_file int64, p_outFile int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_outFile int64 = p_outFile
	_ = l_outFile
	jm_copyToCloud_4__hOOZZ(this, l_file, l_outFile, 0, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_copyToCloud_4__pOOZZ(this int64, p_file int64, p_outFile int64, p_overwriteNewer int64, p_overwriteAll int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_outFile int64 = p_outFile
	_ = l_outFile
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_copyPrepare_4__hOOZZ(this, l_file, l_outFile, l_overwriteNewer, l_overwriteAll))) {
			return 0
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_afb246d5cc33, "Out File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_outFile))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_608967f40bbf, " In File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd515aef347c, " to cloud."))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_cc569ab41fa1, "copyToCloud"))
				if (jexc != 0) {
					break
				}
			}
		}
		var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_outFile)
		_ = l_dataOutputStream
		if (jexc != 0) {
			break
		}
		var l_fileInputStream int64 = AbFileLocalInputStream__new_1(l_file)
		_ = l_fileInputStream
		if (jexc != 0) {
			break
		}
		jm_copy_2__hOO(this, l_fileInputStream, l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILEERROR(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_997306b07572, "Error Copying File File: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_file))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd515aef347c, " to cloud."))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_cc569ab41fa1, "copyToCloud"), l_e)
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
func FileUtil__m_copyPrepare_4__pOOZZ(this int64, p_fromFile int64, p_toFile int64, p_overwriteNewer int64, p_overwriteAll int64) int64 {
	var l_fromFile int64 = p_fromFile
	_ = l_fromFile
	var l_toFile int64 = p_toFile
	_ = l_toFile
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	if jt(jm_exists_0(l_toFile)) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		if jt(l_overwriteAll) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b7c81d73bd9a, "Overwriting File: "))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toFile))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_78721ca3c197, "copyFile"))
				if (jexc != 0) {
					return 0
				}
			}
			jm_delete_0(l_toFile)
			if (jexc != 0) {
				return 0
			}
			jm_createNewFile_0(l_toFile)
			if (jexc != 0) {
				return 0
			}
		} else if jt(jb((jt(jb((jm_lastModified_0(l_toFile) < jm_lastModified_0(l_fromFile)))) && jt(l_overwriteNewer)))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_66c6e98a40d6, "Newer by: "))
				if (jexc != 0) {
					return 0
				}
				jm_appendlong_1__hL(l_stringBuffer, jlsub(jm_lastModified_0(l_fromFile), jm_lastModified_0(l_toFile)))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_af564e0a96d2, "ms "))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ad348218eae8, "Copying File: "))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toFile))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_78721ca3c197, "copyFile"))
				if (jexc != 0) {
					return 0
				}
			}
			jm_delete_0(l_toFile)
			if (jexc != 0) {
				return 0
			}
			jm_createNewFile_0(l_toFile)
			if (jexc != 0) {
				return 0
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_453dae826dd9, "File Already Exists"))
				if (jexc != 0) {
					return 0
				}
				if jt(l_overwriteNewer) {
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6a98088c9c59, " And Is Not Older"))
					if (jexc != 0) {
						return 0
					}
				} else {
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2c24622605f0, " And Not A In Overwrite Mode"))
					if (jexc != 0) {
						return 0
					}
				}
				jm_append_1__hS(l_stringBuffer, jgetf_COLON_SEP(CommonLabels__s_getInstance_0()))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toFile))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_78721ca3c197, "copyFile"))
				if (jexc != 0) {
					return 0
				}
			}
			return 0
		}
	} else {
		jm_createNewFile_0(l_toFile)
		if (jexc != 0) {
			return 0
		}
	}
	return 1
	return 0
	return 0
}
func FileUtil__m_copyFile_2__pOO(this int64, p_fromFile int64, p_toFile int64) int64 {
	var l_fromFile int64 = p_fromFile
	_ = l_fromFile
	var l_toFile int64 = p_toFile
	_ = l_toFile
	jm_copyFile_4__hOOZZ(this, l_fromFile, l_toFile, 0, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_copyFile_4__pOOZZ(this int64, p_fromFile int64, p_toFile int64, p_overwriteNewer int64, p_overwriteAll int64) int64 {
	var l_fromFile int64 = p_fromFile
	_ = l_fromFile
	var l_toFile int64 = p_toFile
	_ = l_toFile
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8270eb4399ea, "Copying "))
			if (jexc != 0) {
				break
			}
			jm_appendlong_1__hI(l_stringBuffer, jm_length_0(l_fromFile))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_caf73be8cc8e, " bytes from File: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_fromFile))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toFile))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_78721ca3c197, "copyFile"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_copyPrepare_4__hOOZZ(this, l_fromFile, l_toFile, l_overwriteNewer, l_overwriteAll))) {
			return 0
		}
		var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_toFile)
		_ = l_dataOutputStream
		if (jexc != 0) {
			break
		}
		var l_fileInputStream int64 = AbFileInputStream__s_createFromAbFile_1__hO(l_fromFile)
		_ = l_fileInputStream
		if (jexc != 0) {
			break
		}
		jm_copy_2__hOO(this, l_fileInputStream, l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILEERROR(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c4cc386863f2, "Error Copying File fromFile: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromFile))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_toFile))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_78721ca3c197, "copyFile"), l_e)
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
func FileUtil__s_getNewDirectory_1__pO(p_fromFile int64) int64 {
	FileUtil__clinit()
	var l_fromFile int64 = p_fromFile
	_ = l_fromFile
	var l_newDirectory int64 = jm_getPath_0(l_fromFile)
	_ = l_newDirectory
	if (jexc != 0) {
		return 0
	}
	var l_separatorChar int64 = jgetf_PATH_START(FilePathData__s_getInstance_0())
	_ = l_separatorChar
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isType_1__hS(AbIOSystem__s_getInstance_0(), jr_literal(&jls_7de543aaea5d, "com.vobject.appengine.java.io"))) {
		l_separatorChar = jgetf_SEPARATOR(AbPathData__s_getInstance_0())
		if (jexc != 0) {
			return 0
		}
	}
	var l_lastIndex int64 = jm_lastIndexOf_1__hS(l_newDirectory, l_separatorChar)
	_ = l_lastIndex
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_lastIndex >= jm_length_0(l_newDirectory)))) {
		l_newDirectory = jm_substring_2__hII(l_newDirectory, 0, ji((jm_length_0(l_newDirectory) - 1)))
		if (jexc != 0) {
			return 0
		}
		l_lastIndex = jm_lastIndexOf_1__hS(l_newDirectory, l_separatorChar)
		if (jexc != 0) {
			return 0
		}
	}
	return jm_substring_2__hII(l_newDirectory, l_lastIndex, jm_length_0(l_newDirectory))
	return 0
	return 0
}
func FileUtil__m_copyDirectoryPortion_6__pOOZZII(this int64, p_fromDirectoryAbPath int64, p_toDirectoryAbPath int64, p_overwriteNewer int64, p_overwriteAll int64, p_current int64, p_total int64) int64 {
	var l_fromDirectoryAbPath int64 = p_fromDirectoryAbPath
	_ = l_fromDirectoryAbPath
	var l_toDirectoryAbPath int64 = p_toDirectoryAbPath
	_ = l_toDirectoryAbPath
	var l_overwriteNewer int64 = p_overwriteNewer
	_ = l_overwriteNewer
	var l_overwriteAll int64 = p_overwriteAll
	_ = l_overwriteAll
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_fromDirectoryAbPath)
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isDirectory_0(l_file))) {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_d75a6752c2ae, "Not a directory: "), jm_getPath_0(l_file))))
		if (jexc != 0) {
			return 0
		}
	}
	var l_fileList int64 = jm_search_2__hOZ(FileUtil__uget_directory(this), l_file, 1)
	_ = l_fileList
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_fileList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e8ca16a865c8, "Searched: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f0d90f878ec, " Total: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, l_size)
	if (jexc != 0) {
		return 0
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
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, l_start)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_75f9d7be4fc1, " - "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, l_end)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
		jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_f9d4b559d837, "copySomeFilesToDirectory()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_nextFile int64 = 0
	_ = l_nextFile
	{
		var l_index int64 = l_start
		_ = l_index
		var jfirst_N80906 bool = true
		_ = jfirst_N80906
		for {
			if (!jfirst_N80906) {
				l_index = ji((l_index + 1))
			}
			jfirst_N80906 = false
			if (!jt(jb((l_index < l_end)))) {
				break
			}
			l_nextFile = jm_get_1__hI(l_fileList, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jm_isDirectory_0(l_nextFile)) {
			} else {
				var l_path int64 = jm_getPath_0(AbPath__new_2(jm_getPath_0(l_nextFile), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
				_ = l_path
				if (jexc != 0) {
					break
				}
				var l_beginIndex int64 = jm_length_0(jm_getPath_0(l_fromDirectoryAbPath))
				_ = l_beginIndex
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_indexOf_1__hS(l_path, URLGLOBALS__s_getWebappPath_0()) < 0))) {
					l_beginIndex = ji((l_beginIndex - jm_length_0(jm_getPath_0(AbPath__new_2(URLGLOBALS__s_getWebappPath_0(), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))))))
					if (jexc != 0) {
						break
					}
				}
				var l_newPath int64 = jr_concat(jm_toFileSystemString_0(l_toDirectoryAbPath), jm_substring_1__hI(l_path, l_beginIndex))
				_ = l_newPath
				if (jexc != 0) {
					break
				}
				var l_toFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(AbPath__new_2(l_newPath, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
				_ = l_toFile
				if (jexc != 0) {
					break
				}
				jm_copyFile_4__hOOZZ(this, l_nextFile, l_toFile, l_overwriteNewer, l_overwriteAll)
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
func FileUtil__m_copyDirectory_2__pOO(this int64, p_fromFile int64, p_to int64) int64 {
	var l_fromFile int64 = p_fromFile
	_ = l_fromFile
	var l_to int64 = p_to
	_ = l_to
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_16bfaa06f551, "Copying Directory from: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_fromFile))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_to))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_34b62f615cde, "copyDirectory"))
			if (jexc != 0) {
				break
			}
		}
		var l_newDirectory int64 = FileUtil__s_getNewDirectory_1__hO(l_fromFile)
		_ = l_newDirectory
		if (jexc != 0) {
			break
		}
		var l_newDirectoryAbPath int64 = AbPath__new_2(jr_concat(jr_concat(jm_getPath_0(l_to), jgetf_SEPARATOR(AbPathData__s_getInstance_0())), l_newDirectory), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_newDirectoryAbPath
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_create_1__hO(FileUtil__uget_directory(this), l_newDirectoryAbPath))) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_116fafa8ef8d, "Failed to create directory: "), jr_strOf(l_newDirectoryAbPath))))
			if (jexc != 0) {
				break
			}
		}
		var l_fileArray int64 = FileWrapperUtil__s_wrapFiles_1__hU(jm_listFiles_0(l_fromFile))
		_ = l_fileArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_fileArray)
		_ = l_size
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8270eb4399ea, "Copying "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, l_size)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d6a1c076e736, " files from: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_fromFile))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_to))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_34b62f615cde, "copyDirectory"))
			if (jexc != 0) {
				break
			}
		}
		var l_file int64 = 0
		_ = l_file
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N82824 bool = true
			_ = jfirst_N82824
			for {
				if (!jfirst_N82824) {
					l_index = ji((l_index + 1))
				}
				jfirst_N82824 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_file = jr_aget(l_fileArray, l_index)
				if (jexc != 0) {
					break
				}
				if jt(jm_isFile_0(l_file)) {
					jm_copyFile_2__hOU(this, l_file, AbFile__s_createAbFilePathAndName_2__hSS(jm_toString_0(l_newDirectoryAbPath), jm_getName_0(l_file)))
					if (jexc != 0) {
						break
					}
				} else if jt(jm_isDirectory_0(l_file)) {
					jm_copyDirectory_2__hOU(this, l_file, AbFile__s_createAbFileFromAbPath_1__hO(l_newDirectoryAbPath))
					if (jexc != 0) {
						break
					}
				} else {
					jthrow(Exception__new_1(jr_literal(&jls_4565eee2da0c, "File Copy Error")))
					if (jexc != 0) {
						break
					}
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILEERROR(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2372ad54b325, "Error Copying Directory fromFile: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromFile))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_to))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), jr_literal(&jls_34b62f615cde, "copyDirectory"), l_e)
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
func FileUtil__m_copy_2__pOO(this int64, p_fromAbPath int64, p_to int64) int64 {
	var l_fromAbPath int64 = p_fromAbPath
	_ = l_fromAbPath
	var l_to int64 = p_to
	_ = l_to
	var l_COPY int64 = jr_literal(&jls_2a14dba450ad, "copy")
	_ = l_COPY
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e1632232dd79, "Copying AbPaths from: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromAbPath))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_to))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), l_COPY)
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_fromAbPath == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_d5b2423b19c3, "Cannot Copy From A Null Location")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_to == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_8ed1092ad491, "Cannot Copy To A Null Location")))
			if (jexc != 0) {
				break
			}
		}
		var l_fromLocationFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_fromAbPath)
		_ = l_fromLocationFile
		if (jexc != 0) {
			break
		}
		var l_toLocationFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_to)
		_ = l_toLocationFile
		if (jexc != 0) {
			break
		}
		if jt(jm_isFile_0(l_fromLocationFile)) {
			if jt(jm_isDirectory_0(l_toLocationFile)) {
				var l_file int64 = AbFile__s_createAbFileWithChild_2__hOS(l_toLocationFile, jm_getName_0(l_fromLocationFile))
				_ = l_file
				if (jexc != 0) {
					break
				}
				jm_copyFile_2__hOO(this, l_fromLocationFile, l_file)
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a3618ce09109, "Copied file="))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getName_0(l_fromLocationFile))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c88ac1a45adc, " from: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_fromLocationFile))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toLocationFile))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
			} else {
				jm_copyFile_2__hOO(this, l_fromLocationFile, l_toLocationFile)
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_06f00e89a684, "Copied file with new name "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c88ac1a45adc, " from: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_fromLocationFile))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_toLocationFile))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
			}
		} else if jt(jb((jt(jm_isDirectory_0(l_fromLocationFile)) && jt(jm_isDirectory_0(l_toLocationFile))))) {
			if jt(jb((jm_charAt_1__hI(jm_toFileSystemString_0(l_fromAbPath), ji((jm_length_0(jm_toFileSystemString_0(l_fromAbPath)) - 1))) == File__sget_separatorChar()))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jr_literal(&jls_fb187088e27a, "Copying subdirectories"), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
				var l_fileArray int64 = FileWrapperUtil__s_wrapFiles_1__hU(jm_listFiles_0(l_fromLocationFile))
				_ = l_fileArray
				if (jexc != 0) {
					break
				}
				{
					var l_index int64 = 0
					_ = l_index
					var jfirst_N84714 bool = true
					_ = jfirst_N84714
					for {
						if (!jfirst_N84714) {
							l_index = ji((l_index + 1))
						}
						jfirst_N84714 = false
						if (!jt(jb((l_index < jr_alen(l_fileArray))))) {
							break
						}
						var l_file int64 = jr_aget(l_fileArray, l_index)
						_ = l_file
						if (jexc != 0) {
							break
						}
						if jt(jm_isFile_0(l_file)) {
							var l_aFile int64 = AbFile__s_createAbFileWithChild_2__hOS(l_toLocationFile, jm_getName_0(l_file))
							_ = l_aFile
							if (jexc != 0) {
								break
							}
							jm_copyFile_2__hOO(this, l_file, l_aFile)
							if (jexc != 0) {
								break
							}
						} else if jt(jm_isDirectory_0(l_file)) {
							jm_copyDirectory_2__hOO(this, l_file, l_toLocationFile)
							if (jexc != 0) {
								break
							}
						} else {
							jthrow(Exception__new_1(jr_literal(&jls_4565eee2da0c, "File Copy Error")))
							if (jexc != 0) {
								break
							}
						}
					}
				}
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jr_literal(&jls_0759692a5354, "Copied subdirectories"), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
			} else {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jr_literal(&jls_9d6a207923ab, "Copyinhg directory"), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
				jm_copyDirectory_2__hOO(this, l_fromLocationFile, l_toLocationFile)
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILE(FileUtil__uget_logConfigTypeFactory(this)))) {
					jm_putF_3__hSOS(FileUtil__uget_logUtil(this), jr_literal(&jls_8c9801bf1071, "Copied directory"), FileUtil__s_getInstance_0(), l_COPY)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FILEERROR(FileUtil__uget_logConfigTypeFactory(this)))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6f02e0804212, "Error Copying fromAbPath: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromAbPath))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_to))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(FileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), FileUtil__s_getInstance_0(), l_COPY, l_e)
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
func FileUtil__m_shouldSkip_2__pOA(this int64, p_file int64, p_skipFiles int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_skipFiles int64 = p_skipFiles
	_ = l_skipFiles
	var l_size int64 = jr_alen(l_skipFiles)
	_ = l_size
	var l_skipFile int64 = 0
	_ = l_skipFile
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N86563 bool = true
		_ = jfirst_N86563
		for {
			if (!jfirst_N86563) {
				l_index = ji((l_index + 1))
			}
			jfirst_N86563 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_skipFile = jr_aget(l_skipFiles, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getPath_0(l_file), l_skipFile) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileUtil__m_write_2__pSS(this int64, p_filePath int64, p_string int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	var l_string int64 = p_string
	_ = l_string
	var l_dataOutputStream int64 = 0
	_ = l_dataOutputStream
	for {
		PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), FileUtil__uget_WRITE_LABEL(this)), l_filePath), FileUtil__uget_DATA_LABEL(this)), l_string)), this, FileUtil__uget_WRITE_METHOD(this))
		if (jexc != 0) {
			break
		}
		var l_fileInputStreamFactory int64 = FileStreamFactory__s_getInstance_0()
		_ = l_fileInputStreamFactory
		if (jexc != 0) {
			break
		}
		var l_fileOutputStream int64 = jm_getFileOutputStreamInstance_2__hSS(l_fileInputStreamFactory, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), l_filePath)
		_ = l_fileOutputStream
		if (jexc != 0) {
			break
		}
		l_dataOutputStream = AbDataOutputStream__new_1(l_fileOutputStream)
		if (jexc != 0) {
			break
		}
		jm_write_3__hUII(l_dataOutputStream, jm_getBytes_0(l_string), 0, jm_length_0(l_string))
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N86975 int64 = jexc
		_ = jsave_N86975
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N86975
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileUtil__m_loadFileAsList_3__pOIA(this int64, p_file int64, p_max int64, p_byteArray1 int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_max int64 = p_max
	_ = l_max
	var l_byteArray1 int64 = p_byteArray1
	_ = l_byteArray1
	return jm_loadFileAsList_3__hOIA(FileUtil2__s_getInstance_0(), l_file, l_max, l_byteArray1)
	return 0
	return 0
}
var jls_87f368d76003 int64 = 0
var jls_d6bb570536a0 int64 = 0
var jls_7bdea6580762 int64 = 0
var jls_a379b2c1aba6 int64 = 0
var jls_afb246d5cc33 int64 = 0
var jls_608967f40bbf int64 = 0
var jls_fd515aef347c int64 = 0
var jls_cc569ab41fa1 int64 = 0
var jls_997306b07572 int64 = 0
var jls_b7c81d73bd9a int64 = 0
var jls_78721ca3c197 int64 = 0
var jls_66c6e98a40d6 int64 = 0
var jls_af564e0a96d2 int64 = 0
var jls_ad348218eae8 int64 = 0
var jls_453dae826dd9 int64 = 0
var jls_6a98088c9c59 int64 = 0
var jls_2c24622605f0 int64 = 0
var jls_8270eb4399ea int64 = 0
var jls_caf73be8cc8e int64 = 0
var jls_61b738b17322 int64 = 0
var jls_c4cc386863f2 int64 = 0
var jls_7de543aaea5d int64 = 0
var jls_d75a6752c2ae int64 = 0
var jls_e8ca16a865c8 int64 = 0
var jls_7f0d90f878ec int64 = 0
var jls_a164424b4c0e int64 = 0
var jls_75f9d7be4fc1 int64 = 0
var jls_f9d4b559d837 int64 = 0
var jls_16bfaa06f551 int64 = 0
var jls_34b62f615cde int64 = 0
var jls_116fafa8ef8d int64 = 0
var jls_d6a1c076e736 int64 = 0
var jls_4565eee2da0c int64 = 0
var jls_2372ad54b325 int64 = 0
var jls_2a14dba450ad int64 = 0
var jls_e1632232dd79 int64 = 0
var jls_d5b2423b19c3 int64 = 0
var jls_8ed1092ad491 int64 = 0
var jls_a3618ce09109 int64 = 0
var jls_c88ac1a45adc int64 = 0
var jls_06f00e89a684 int64 = 0
var jls_fb187088e27a int64 = 0
var jls_0759692a5354 int64 = 0
var jls_9d6a207923ab int64 = 0
var jls_8c9801bf1071 int64 = 0
var jls_6f02e0804212 int64 = 0

