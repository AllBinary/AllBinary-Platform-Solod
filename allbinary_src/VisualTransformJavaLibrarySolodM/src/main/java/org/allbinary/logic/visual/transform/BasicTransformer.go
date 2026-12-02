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
// jpackage org.allbinary.logic.visual.transform
// jclass BasicTransformer extends AbTransformer
// jfield BasicTransformer logUtil streamUtil abeClientInformation
var BasicTransformer__sinit int64 = 0
func BasicTransformer__clinit() int64 {
	if (BasicTransformer__sinit != 0) {
		return 0
	}
	BasicTransformer__sinit = 1
	AbTransformer__clinit()
	return 0
	return 0
}
func BasicTransformer__initFields(this int64) int64 {
	BasicTransformer__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicTransformer__uset_streamUtil(this, StreamUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTransformer__init_2(this int64, p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	AbTransformer__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	BasicTransformer__initFields(this)
	BasicTransformer__uset_abeClientInformation(this, l_abeClientInformation)
	jm_setTemplateAsInputStream_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTransformer__new_2(p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	BasicTransformer__clinit()
	var this int64 = jnew(jcid_BasicTransformer, jsize_BasicTransformer)
	_ = this
	BasicTransformer__init_2(this, p_abeClientInformation, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicTransformer__m_setEncryptedTemplateFileAsInputStream_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_outputStream int64 = 0
	_ = l_outputStream
	var l_inputStream int64 = 0
	_ = l_inputStream
	for {
		l_outputStream = ByteArrayOutputStream__new_0()
		if (jexc != 0) {
			break
		}
		l_inputStream = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
		if (jexc != 0) {
			break
		}
		l_outputStream = jm_get_3__hOOA(BasicTransformer__uget_streamUtil(this), l_inputStream, l_outputStream, jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		var l_abCrypt int64 = AbCrypt__new_2(KeySpecFactory__sget_DESEDE(), jm_getKey_2__hOS(AbKeys__s_getInstance_0(), BasicTransformer__uget_abeClientInformation(this), jm_getAbsolutePath_0(l_file)))
		_ = l_abCrypt
		if (jexc != 0) {
			break
		}
		var l_decrypted int64 = jm_decrypt_1__hU(l_abCrypt, jm_toByteArray_0(l_outputStream))
		_ = l_decrypted
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jr_concat(jr_literal(&jls_e9e89e54b67d, "Decrypted Template: \x0a"), jr_strOf(jr_newString1(l_decrypted))), this, jr_literal(&jls_29e6051c9648, "setEncryptedTemplateFileAsInputStream(file)"))
			if (jexc != 0) {
				break
			}
		}
		jm_setInputStream_1__hO(this, ByteArrayInputStream__new_1(l_decrypted))
		if (jexc != 0) {
			break
		}
		jm_setURIResolver_1__hO(this, BasicUriResolver__new_1(jgetf_ENCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9587f3b2cfcc, "Failed to get Encrypted File: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_file))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4f1bcbb1fd92, " \x0aName:"))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_file))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(BasicTransformer__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_69aa1936fa8c, "setEncryptedTemplateFileAsInputStream()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N73428 int64 = jexc
		_ = jsave_N73428
		jexc = 0
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_outputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N73428
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTransformer__m_setEncryptedTemplateAsInputStream_0(this int64) int64 {
	var l_outputStream int64 = 0
	_ = l_outputStream
	var l_inputStream int64 = 0
	_ = l_inputStream
	for {
		l_outputStream = ByteArrayOutputStream__new_0()
		if (jexc != 0) {
			break
		}
		l_inputStream = ByteArrayInputStream__new_1(jm_getBytes_0(jm_getTemplate_0(jm_getTransformInfoInterface_0(this))))
		if (jexc != 0) {
			break
		}
		l_outputStream = jm_get_3__hOOA(BasicTransformer__uget_streamUtil(this), l_inputStream, l_outputStream, jr_newArray(16384))
		if (jexc != 0) {
			break
		}
		var l_abCrypt int64 = AbCrypt__new_2(KeySpecFactory__sget_DESEDE(), jm_getKey_2__hOS(AbKeys__s_getInstance_0(), BasicTransformer__uget_abeClientInformation(this), jm_getName_0(jm_getTransformInfoInterface_0(this))))
		_ = l_abCrypt
		if (jexc != 0) {
			break
		}
		var l_decrypted int64 = jm_decrypt_1__hU(l_abCrypt, jm_toByteArray_0(l_outputStream))
		_ = l_decrypted
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jr_concat(jr_literal(&jls_e9e89e54b67d, "Decrypted Template: \x0a"), jm_toString_0(l_decrypted)), this, jr_literal(&jls_686b197d592a, "setEncryptedTemplateAsInputStream()"))
			if (jexc != 0) {
				break
			}
		}
		jm_setInputStream_1__hO(this, ByteArrayInputStream__new_1(l_decrypted))
		if (jexc != 0) {
			break
		}
		jm_setURIResolver_1__hO(this, BasicUriResolver__new_1(jgetf_ENCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicTransformer__uget_logUtil(this), jr_concat(jr_literal(&jls_2d7856008272, "Failed to set with template: "), jr_strOf(jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this)))), this, jr_literal(&jls_69aa1936fa8c, "setEncryptedTemplateFileAsInputStream()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N74571 int64 = jexc
		_ = jsave_N74571
		jexc = 0
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_outputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N74571
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTransformer__m_setTemplateAsInputStream_0(this int64) int64 {
	var l_inputStream int64 = 0
	_ = l_inputStream
	var l_outputStream int64 = 0
	_ = l_outputStream
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jm_log_0(jm_getTransformInfoInterface_0(this)), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
			if (jexc != 0) {
				break
			}
		}
		var l_transformInfoTemplateData int64 = TransformInfoTemplateData__s_getInstance_0()
		_ = l_transformInfoTemplateData
		if (jexc != 0) {
			break
		}
		var l_pathUtil int64 = PathUtil__s_getInstance_0()
		_ = l_pathUtil
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this)) != 0))) {
			var l_extension int64 = jm_getExtensionWithAbPath_1__hU(l_pathUtil, jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this)))
			_ = l_extension
			if (jexc != 0) {
				break
			}
			var l_filePath int64 = jm_getWithoutExtensionWithAbPath_1__hU(l_pathUtil, jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this)))
			_ = l_filePath
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jm_log_0(jm_getTransformInfoInterface_0(this)), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
				if (jexc != 0) {
					break
				}
			}
			if jt(jb((jm_compareTo_1__hS(l_extension, jgetf_UNCRYPTED_EXTENSION(l_transformInfoTemplateData)) == 0))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_filePath)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_ENCRYPTED_EXTENSION(l_transformInfoTemplateData))
				if (jexc != 0) {
					break
				}
				var l_encFile int64 = AbFile__s_createAbFile_1__hS(jm_toString_0(l_stringBuffer))
				_ = l_encFile
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jm_log_0(jm_getTransformInfoInterface_0(this)), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
					if (jexc != 0) {
						break
					}
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
					l_stringBuffer = StringMaker__new_0()
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2073cfa0cbc6, "Encrypted Template File isFile="))
					if (jexc != 0) {
						break
					}
					jm_appendboolean_1__hZ(l_stringBuffer, jm_isFile_0(l_encFile))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_157012d8292d, "\x0aEncTemplateFilePath: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getPath_0(l_encFile))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
					if (jexc != 0) {
						break
					}
				}
				if jt(jm_isFile_0(l_encFile)) {
					jm_setEncryptedTemplateFileAsInputStream_1__hO(this, l_encFile)
					if (jexc != 0) {
						break
					}
					return 0
				} else {
					var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hU(jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this)))
					_ = l_file
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jm_log_0(jm_getTransformInfoInterface_0(this)), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
						if (jexc != 0) {
							break
						}
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jr_concat(jr_literal(&jls_4adf47fb0793, "Template File isFile="), jr_strOfBool(jm_isFile_0(l_file))), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"))
						if (jexc != 0) {
							break
						}
					}
					if jt(jm_isFile_0(l_file)) {
						l_inputStream = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
						if (jexc != 0) {
							break
						}
						l_outputStream = ByteArrayOutputStream__new_0()
						if (jexc != 0) {
							break
						}
						l_outputStream = jm_get_3__hOOA(BasicTransformer__uget_streamUtil(this), l_inputStream, l_outputStream, jr_newArray(16384))
						if (jexc != 0) {
							break
						}
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(BasicTransformer__uget_logUtil(this), jr_concat(jr_literal(&jls_40fd7bcd4bd1, "Template: "), jm_toString_0(l_outputStream)), this, jr_literal(&jls_783f4ed5d302, "getTemplateAsInputStream()"))
							if (jexc != 0) {
								break
							}
						}
						jm_setInputStream_1__hO(this, ByteArrayInputStream__new_1(jm_toByteArray_0(l_outputStream)))
						if (jexc != 0) {
							break
						}
						jm_setURIResolver_1__hO(this, BasicUriResolver__new_1(jgetf_UNCRYPTED_EXTENSION(l_transformInfoTemplateData)))
						if (jexc != 0) {
							break
						}
						return 0
					}
				}
			} else if jt(jb((jm_compareTo_1__hS(l_extension, jgetf_ENCRYPTED_EXTENSION(l_transformInfoTemplateData)) == 0))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_filePath)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_ENCRYPTED_EXTENSION(l_transformInfoTemplateData))
				if (jexc != 0) {
					break
				}
				var l_file int64 = AbFile__s_createAbFile_1__hS(jm_toString_0(l_stringBuffer))
				_ = l_file
				if (jexc != 0) {
					break
				}
				if jt(jm_isFile_0(l_file)) {
					jm_setEncryptedTemplateFileAsInputStream_1__hO(this, l_file)
					if (jexc != 0) {
						break
					}
				}
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_e5e2c5abf8b8, "View Template File Type Is Not Recognized: "), jr_strOf(jm_getTemplateFilePath_0(jm_getTransformInfoInterface_0(this))))))
				if (jexc != 0) {
					break
				}
			}
		} else {
			jm_setEncryptedTemplateAsInputStream_0(this)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicTransformer__uget_logUtil(this), jr_literal(&jls_3264df359ff6, "Failed to get Template Data"), this, jr_literal(&jls_94ccdc5fca0c, "setTemplateAsInputStream()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N75535 int64 = jexc
		_ = jsave_N75535
		jexc = 0
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_outputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(BasicTransformer__uget_streamUtil(this), l_inputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N75535
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_literal(&jls_986fc703efba, "Error setTemplateAsInputStream()")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e9e89e54b67d int64 = 0
var jls_29e6051c9648 int64 = 0
var jls_9587f3b2cfcc int64 = 0
var jls_4f1bcbb1fd92 int64 = 0
var jls_69aa1936fa8c int64 = 0
var jls_686b197d592a int64 = 0
var jls_2d7856008272 int64 = 0
var jls_94ccdc5fca0c int64 = 0
var jls_2073cfa0cbc6 int64 = 0
var jls_157012d8292d int64 = 0
var jls_4adf47fb0793 int64 = 0
var jls_40fd7bcd4bd1 int64 = 0
var jls_783f4ed5d302 int64 = 0
var jls_e5e2c5abf8b8 int64 = 0
var jls_3264df359ff6 int64 = 0
var jls_986fc703efba int64 = 0

