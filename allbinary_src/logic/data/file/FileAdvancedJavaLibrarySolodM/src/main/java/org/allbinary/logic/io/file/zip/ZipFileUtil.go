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
// jpackage org.allbinary.logic.io.file.zip
// jclass ZipFileUtil extends Object
// jfield ZipFileUtil logUtil commonStrings
var ZipFileUtil__sinit int64 = 0
var ZipFileUtil__sv_instance int64 = 0
func ZipFileUtil__sget_instance() int64 {
	ZipFileUtil__clinit()
	return ZipFileUtil__sv_instance
	return 0
}
func ZipFileUtil__sset_instance(v int64) int64 {
	ZipFileUtil__clinit()
	ZipFileUtil__sv_instance = v
	return v
	return 0
}
func ZipFileUtil__clinit() int64 {
	if (ZipFileUtil__sinit != 0) {
		return 0
	}
	ZipFileUtil__sinit = 1
	Object__clinit()
	ZipFileUtil__sv_instance = ZipFileUtil__new_0()
	return 0
	return 0
}
func ZipFileUtil__initFields(this int64) int64 {
	ZipFileUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ZipFileUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ZipFileUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ZipFileUtil__initFields(this)
	return 0
}
func ZipFileUtil__new_0() int64 {
	ZipFileUtil__clinit()
	var this int64 = jnew(jcid_ZipFileUtil, jsize_ZipFileUtil)
	_ = this
	ZipFileUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ZipFileUtil__s_getInstance_0() int64 {
	ZipFileUtil__clinit()
	return ZipFileUtil__sget_instance()
	return 0
	return 0
}
func ZipFileUtil__m_create_2__pSO(this int64, p_outFilename int64, p_fileBasicArrayList int64) int64 {
	var l_outFilename int64 = p_outFilename
	_ = l_outFilename
	var l_fileBasicArrayList int64 = p_fileBasicArrayList
	_ = l_fileBasicArrayList
	for {
		var l_zipFile int64 = AbFile__s_createAbFile_1__hS(l_outFilename)
		_ = l_zipFile
		if (jexc != 0) {
			break
		}
		if jt(jm_exists_0(l_zipFile)) {
			jm_delete_0(l_zipFile)
			if (jexc != 0) {
				break
			}
		}
		jm_createNewFile_0(l_zipFile)
		if (jexc != 0) {
			break
		}
		var l_outputStream int64 = ZipOutputStream__new_1(AbFileOutputStream__s_createFromAbFile_1__hO(l_zipFile))
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		var l_streamUtil int64 = StreamUtil__s_getInstance_0()
		_ = l_streamUtil
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_byteArray int64 = jr_newArray(16384)
		_ = l_byteArray
		if (jexc != 0) {
			break
		}
		var l_fileInputStream int64 = 0
		_ = l_fileInputStream
		var l_size int64 = jm_size_0(l_fileBasicArrayList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_current int64 = 0
		_ = l_current
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N72468 bool = true
			_ = jfirst_N72468
			for {
				if (!jfirst_N72468) {
					l_i = ji((l_i + 1))
				}
				jfirst_N72468 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_file int64 = jm_get_1__hI(l_fileBasicArrayList, l_i)
				_ = l_file
				if (jexc != 0) {
					break
				}
				if jt(jm_isDirectory_0(l_file)) {
				} else if jt(jm_isFile_0(l_file)) {
					jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
					if (jexc != 0) {
						break
					}
					jm_appendint_1__hI(l_stringBuffer, l_current)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_881872fce856, " Creating Zip File Entry: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(ZipFileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b1bea21ead14, "create()"))
					if (jexc != 0) {
						break
					}
					for {
						l_fileInputStream = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
						if (jexc != 0) {
							break
						}
						jm_putNextEntry_1__hO(l_outputStream, ZipEntry__new_1(jm_getPath_0(l_file)))
						if (jexc != 0) {
							break
						}
						jm_get_3__hOOA(l_streamUtil, l_fileInputStream, l_outputStream, l_byteArray)
						if (jexc != 0) {
							break
						}
						jm_closeEntry_0(l_outputStream)
						if (jexc != 0) {
							break
						}
						jm_close_1__hO(l_streamUtil, l_fileInputStream)
						if (jexc != 0) {
							break
						}
						break
					}
					if ((jexc != 0) && (jr_catch(jcid_Exception))) {
						var l_e int64 = jexc
						_ = l_e
						jexc = 0
						jm_putF_3__hSOS(ZipFileUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_3d9ca3985cc1, "Skipping File (Probably Local): "), jm_getPath_0(l_file)), this, jr_literal(&jls_b1bea21ead14, "create()"))
						if (jexc != 0) {
							break
						}
					}
					if (jexc != 0) {
						break
					}
				}
				l_current = ji((l_current + 1))
			}
		}
		if (jexc != 0) {
			break
		}
		jm_close_1__hO(l_streamUtil, l_outputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(ZipFileUtil__uget_logUtil(this), jgetf_EXCEPTION(ZipFileUtil__uget_commonStrings(this)), this, jr_literal(&jls_8fc7d2a8450c, "create"), l_e)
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
func ZipFileUtil__m_unzip_3__pSOS(this int64, p_path int64, p_zipFile int64, p_fileName int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_zipFile int64 = p_zipFile
	_ = l_zipFile
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_buffer int64 = jr_newArray(16384)
	_ = l_buffer
	if (jexc != 0) {
		return 0
	}
	var l_inputStream int64 = 0
	_ = l_inputStream
	for {
		l_inputStream = ZipInputStream__new_1(AbFileInputStream__s_createFromAbFile_1__hO(l_zipFile))
		if (jexc != 0) {
			break
		}
		var l_zipEntry int64 = 0
		_ = l_zipEntry
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_fileUtil int64 = FileUtil__s_getInstance_0()
		_ = l_fileUtil
		if (jexc != 0) {
			break
		}
		for jt(jb(((jasg(&l_zipEntry, jm_getNextEntry_0(l_inputStream))) != 0))) {
			var l_entryName int64 = jm_getName_0(l_zipEntry)
			_ = l_entryName
			if (jexc != 0) {
				break
			}
			if jt(jm_isDirectory_0(l_zipEntry)) {
			} else {
				var l_entryFile int64 = AbFile__s_createAbFile_1__hS(jr_concat(l_path, l_entryName))
				_ = l_entryFile
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b0a16c4fe995, "ZipEntry Name: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_entryName)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4eef2cfed8d7, " isFile: "))
				if (jexc != 0) {
					break
				}
				jm_appendboolean_1__hZ(l_stringBuffer, jm_isFile_0(l_entryFile))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_20fb391aa820, " isDirectory: "))
				if (jexc != 0) {
					break
				}
				jm_appendboolean_1__hZ(l_stringBuffer, jm_isDirectory_0(l_entryFile))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ce88c7fb9f4c, " getParent: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getParent_0(l_entryFile))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(ZipFileUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b9e4dcd2e1a9, "unzip"))
				if (jexc != 0) {
					break
				}
				var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_entryFile)
				_ = l_dataOutputStream
				if (jexc != 0) {
					break
				}
				jm_write_3__hOOA(l_fileUtil, l_inputStream, l_dataOutputStream, l_buffer)
				if (jexc != 0) {
					break
				}
			}
			jm_closeEntry_0(l_inputStream)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N73424 int64 = jexc
		_ = jsave_N73424
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73424
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_881872fce856 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_3d9ca3985cc1 int64 = 0
var jls_8fc7d2a8450c int64 = 0
var jls_b0a16c4fe995 int64 = 0
var jls_4eef2cfed8d7 int64 = 0
var jls_20fb391aa820 int64 = 0
var jls_ce88c7fb9f4c int64 = 0
var jls_b9e4dcd2e1a9 int64 = 0

