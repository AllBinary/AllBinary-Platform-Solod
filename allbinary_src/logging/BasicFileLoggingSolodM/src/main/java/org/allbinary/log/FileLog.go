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
// jpackage org.allbinary.log
// jclass FileLog extends Object
var FileLog__sinit int64 = 0
var FileLog__sv_stringUtil int64 = 0
func FileLog__sget_stringUtil() int64 {
	FileLog__clinit()
	return FileLog__sv_stringUtil
	return 0
}
func FileLog__sset_stringUtil(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_stringUtil = v
	return v
	return 0
}
var FileLog__sv_logLength int64 = 0
func FileLog__sget_logLength() int64 {
	FileLog__clinit()
	return FileLog__sv_logLength
	return 0
}
func FileLog__sset_logLength(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_logLength = v
	return v
	return 0
}
var FileLog__sv_logPath int64 = 0
func FileLog__sget_logPath() int64 {
	FileLog__clinit()
	return FileLog__sv_logPath
	return 0
}
func FileLog__sset_logPath(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_logPath = v
	return v
	return 0
}
var FileLog__sv_extension int64 = 0
func FileLog__sget_extension() int64 {
	FileLog__clinit()
	return FileLog__sv_extension
	return 0
}
func FileLog__sset_extension(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_extension = v
	return v
	return 0
}
var FileLog__sv_fileName int64 = 0
func FileLog__sget_fileName() int64 {
	FileLog__clinit()
	return FileLog__sv_fileName
	return 0
}
func FileLog__sset_fileName(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_fileName = v
	return v
	return 0
}
var FileLog__sv_backupFileName int64 = 0
func FileLog__sget_backupFileName() int64 {
	FileLog__clinit()
	return FileLog__sv_backupFileName
	return 0
}
func FileLog__sset_backupFileName(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_backupFileName = v
	return v
	return 0
}
var FileLog__sv_ORG_ALLBINARY int64 = 0
func FileLog__sget_ORG_ALLBINARY() int64 {
	FileLog__clinit()
	return FileLog__sv_ORG_ALLBINARY
	return 0
}
func FileLog__sset_ORG_ALLBINARY(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_ORG_ALLBINARY = v
	return v
	return 0
}
var FileLog__sv_firstTime int64 = 0
func FileLog__sget_firstTime() int64 {
	FileLog__clinit()
	return FileLog__sv_firstTime
	return 0
}
func FileLog__sset_firstTime(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_firstTime = v
	return v
	return 0
}
var FileLog__sv_logFile int64 = 0
func FileLog__sget_logFile() int64 {
	FileLog__clinit()
	return FileLog__sv_logFile
	return 0
}
func FileLog__sset_logFile(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_logFile = v
	return v
	return 0
}
var FileLog__sv_logFileBak int64 = 0
func FileLog__sget_logFileBak() int64 {
	FileLog__clinit()
	return FileLog__sv_logFileBak
	return 0
}
func FileLog__sset_logFileBak(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_logFileBak = v
	return v
	return 0
}
var FileLog__sv_fileOut int64 = 0
func FileLog__sget_fileOut() int64 {
	FileLog__clinit()
	return FileLog__sv_fileOut
	return 0
}
func FileLog__sset_fileOut(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_fileOut = v
	return v
	return 0
}
var FileLog__sv_backupIndex int64 = 0
func FileLog__sget_backupIndex() int64 {
	FileLog__clinit()
	return FileLog__sv_backupIndex
	return 0
}
func FileLog__sset_backupIndex(v int64) int64 {
	FileLog__clinit()
	FileLog__sv_backupIndex = v
	return v
	return 0
}
func FileLog__clinit() int64 {
	if (FileLog__sinit != 0) {
		return 0
	}
	FileLog__sinit = 1
	Object__clinit()
	FileLog__sv_stringUtil = StringUtil__s_getInstance_0()
	FileLog__sv_logLength = 33000000
	FileLog__sv_logPath = jr_literal(&jls_ffca13d632af, "g:\\log\\")
	FileLog__sv_extension = jr_newString1(jr_literal(&jls_2e04277fd006, "dat"))
	FileLog__sv_fileName = jr_newString1(jr_concat(jr_literal(&jls_591d6635654d, "log."), FileLog__sget_extension()))
	FileLog__sv_backupFileName = jm_concat_1__hS(FileLog__sget_fileName(), jr_literal(&jls_670481f62fea, ".bak"))
	FileLog__sv_ORG_ALLBINARY = jr_literal(&jls_24f278e907fa, "org.allbinary: ")
	FileLog__sv_firstTime = 1
	FileLog__sv_logFile = File__new_2(FileLog__sget_logPath(), FileLog__sget_fileName())
	return 0
	return 0
}
func FileLog__initFields(this int64) int64 {
	return 0
	return 0
}
func FileLog__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileLog__initFields(this)
	return 0
	return 0
}
func FileLog__new_0() int64 {
	FileLog__clinit()
	var this int64 = jnew(jcid_FileLog, jsize_FileLog)
	_ = this
	FileLog__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileLog__s_createLogFile_0() int64 {
	FileLog__clinit()
	for {
		FileLog__sset_logFile(File__new_2(FileLog__uget_logPath(0), FileLog__uget_fileName(0)))
		if (jexc != 0) {
			break
		}
		if jt(jnot(FileLog__sget_firstTime())) {
			FileLog__sset_fileOut(BufferedWriter__new_1(FileWriter__new_1(FileLog__uget_logFile(0))))
			if (jexc != 0) {
				break
			}
		} else {
			FileLog__sset_firstTime(0)
			var l_raFile int64 = RandomAccessFile__new_2(FileLog__uget_logFile(0), jr_literal(&jls_5d03640d8327, "rw"))
			_ = l_raFile
			if (jexc != 0) {
				break
			}
			jm_seek_1__hI(l_raFile, jm_length_0(l_raFile))
			if (jexc != 0) {
				break
			}
			FileLog__sset_fileOut(BufferedWriter__new_1(FileWriter__new_1(jm_getFD_0(l_raFile))))
			if (jexc != 0) {
				break
			}
		}
		var l_canWrite int64 = jm_canWrite_0(FileLog__sget_logFile())
		_ = l_canWrite
		if (jexc != 0) {
			break
		}
		return l_canWrite
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jr_println(jr_concat(jr_literal(&jls_b25762946370, "Error Creating Log: "), jr_strOf(l_e)))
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
func FileLog__s_createLogFileBackup_0() int64 {
	FileLog__clinit()
	for {
		var l_stringMaker int64 = StringMaker__new_0()
		_ = l_stringMaker
		if (jexc != 0) {
			break
		}
		FileLog__sset_logFileBak(File__new_2(FileLog__uget_logPath(0), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(l_stringMaker, FileLog__uget_backupFileName(0)), jgetf_PERIOD(CommonSeps__s_getInstance_0())), FileLog__uget_backupIndex(0)))))
		if (jexc != 0) {
			break
		}
		for jt(jm_isFile_0(FileLog__sget_logFileBak())) {
			FileLog__sset_backupIndex(ji((FileLog__sget_backupIndex() + 1)))
			jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
			if (jexc != 0) {
				break
			}
			FileLog__sset_logFileBak(File__new_2(FileLog__uget_logPath(0), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(l_stringMaker, FileLog__uget_backupFileName(0)), jgetf_PERIOD(CommonSeps__s_getInstance_0())), FileLog__uget_backupIndex(0)))))
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		var l_line int64 = jr_literal(&jls_9d4568c009d2, "")
		_ = l_line
		if (jexc != 0) {
			break
		}
		var l_tmpOut int64 = BufferedWriter__new_1(FileWriter__new_1(FileLog__uget_logFileBak(0)))
		_ = l_tmpOut
		if (jexc != 0) {
			break
		}
		var l_tmpIn int64 = BufferedReader__new_1(FileReader__new_1(FileLog__uget_logFile(0)))
		_ = l_tmpIn
		if (jexc != 0) {
			break
		}
		for jt(jm_ready_0(l_tmpIn)) {
			l_line = jm_readLine_0(l_tmpIn)
			if (jexc != 0) {
				break
			}
			jm_write_3__hSII(l_tmpOut, l_line, 0, jm_length_0(l_line))
			if (jexc != 0) {
				break
			}
			jm_newLine_0(l_tmpOut)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_tmpOut)
		if (jexc != 0) {
			break
		}
		jm_close_0(l_tmpOut)
		if (jexc != 0) {
			break
		}
		jm_close_0(l_tmpIn)
		if (jexc != 0) {
			break
		}
		jm_delete_0(FileLog__sget_logFile())
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jr_println(jr_concat(jr_literal(&jls_c9a8815bf03a, "Error Creating Backup: "), jr_strOf(l_e)))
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
func FileLog__s_put_3__pSOS(p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
	FileLog__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return FileLog__s_put_4__hSOSN(l_specialMessage, l_anyType, l_functionName, 0)
	return 0
	return 0
}
func FileLog__s_put_4__pSOSO(p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
	FileLog__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		if jt(jb((FileLog__sget_firstTime() == 1))) {
			FileLog__s_createLogFileBackup_0()
			if (jexc != 0) {
				break
			}
			if jt(jb((FileLog__s_createLogFile_0() == 0))) {
				return jr_newString1(jr_literal(&jls_c753b8ac546b, "Log File Creation Error"))
			}
		}
		var l_length int64 = jm_length_0(FileLog__sget_logFile())
		_ = l_length
		if (jexc != 0) {
			break
		}
		if jt(jb((l_length > FileLog__sget_logLength()))) {
			if jt(jb((jt(jnot((FileLog__s_createLogFileBackup_0()))) || jt(jb((FileLog__s_createLogFile_0() == 0)))))) {
				return jr_newString1(jr_literal(&jls_195e2dcedd47, "Couldn't Create a Backup file"))
			}
		}
		var l_className int64 = jr_newString1(jgetf_NULL_STRING(FileLog__uget_stringUtil(0)))
		_ = l_className
		if (jexc != 0) {
			break
		}
		if jt(jb((l_functionName == 0))) {
			l_functionName = jr_newString1(jgetf_NULL_STRING(FileLog__sget_stringUtil()))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_specialMessage == 0))) {
			l_specialMessage = jr_newString1(jgetf_NULL_STRING(FileLog__sget_stringUtil()))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jr_classNameOf(l_anyType) != 0))) {
			l_className = jr_newString1(jr_classNameOf(l_anyType))
			if (jexc != 0) {
				break
			}
		}
		var l_message int64 = jm_get_4__hSSSO(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage, l_exception)
		_ = l_message
		if (jexc != 0) {
			break
		}
		jm_write_3__hSII(FileLog__sget_fileOut(), l_message, 0, jm_length_0(l_message))
		if (jexc != 0) {
			break
		}
		jm_newLine_0(FileLog__sget_fileOut())
		if (jexc != 0) {
			break
		}
		jm_flush_0(FileLog__sget_fileOut())
		if (jexc != 0) {
			break
		}
		return jr_newString1(jr_concat(FileLog__sget_ORG_ALLBINARY(), l_message))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_newString1(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileLog__s_put_3__pSSS(p_specialMessage int64, p_className int64, p_functionName int64) int64 {
	FileLog__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return FileLog__s_put_4__hSSSN(l_specialMessage, l_className, l_functionName, 0)
	return 0
	return 0
}
func FileLog__s_put_4__pSSSO(p_specialMessage int64, p_className int64, p_functionName int64, p_exception int64) int64 {
	FileLog__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	for {
		if jt(jb((FileLog__sget_firstTime() == 1))) {
			FileLog__s_createLogFileBackup_0()
			if (jexc != 0) {
				break
			}
			if jt(jb((FileLog__s_createLogFile_0() == 0))) {
				return jr_newString1(jr_literal(&jls_c753b8ac546b, "Log File Creation Error"))
			}
		}
		var l_length int64 = jm_length_0(FileLog__sget_logFile())
		_ = l_length
		if (jexc != 0) {
			break
		}
		if jt(jb((l_length > FileLog__sget_logLength()))) {
			if jt(jb((jt(jnot((FileLog__s_createLogFileBackup_0()))) || jt(jb((FileLog__s_createLogFile_0() == 0)))))) {
				return jr_newString1(jr_literal(&jls_195e2dcedd47, "Couldn't Create a Backup file"))
			}
		}
		if jt(jb((l_functionName == 0))) {
			l_functionName = jr_newString1(jgetf_NULL_STRING(FileLog__sget_stringUtil()))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_specialMessage == 0))) {
			l_specialMessage = jr_newString1(jgetf_NULL_STRING(FileLog__sget_stringUtil()))
			if (jexc != 0) {
				break
			}
		}
		var l_message int64 = jm_get_4__hSSSO(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage, l_exception)
		_ = l_message
		if (jexc != 0) {
			break
		}
		jm_write_3__hSII(FileLog__sget_fileOut(), l_message, 0, jm_length_0(l_message))
		if (jexc != 0) {
			break
		}
		jm_newLine_0(FileLog__sget_fileOut())
		if (jexc != 0) {
			break
		}
		jm_flush_0(FileLog__sget_fileOut())
		if (jexc != 0) {
			break
		}
		return jr_newString1(jr_concat(FileLog__sget_ORG_ALLBINARY(), l_message))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_newString1(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileLog__s_getFilePath_0() int64 {
	FileLog__clinit()
	return jr_concat(FileLog__sget_logPath(), FileLog__sget_fileName())
	return 0
	return 0
}
var jls_ffca13d632af int64 = 0
var jls_2e04277fd006 int64 = 0
var jls_591d6635654d int64 = 0
var jls_670481f62fea int64 = 0
var jls_24f278e907fa int64 = 0
var jls_5d03640d8327 int64 = 0
var jls_b25762946370 int64 = 0
var jls_9d4568c009d2 int64 = 0
var jls_c9a8815bf03a int64 = 0
var jls_c753b8ac546b int64 = 0
var jls_195e2dcedd47 int64 = 0
var jls_b1867a11ff92 int64 = 0

