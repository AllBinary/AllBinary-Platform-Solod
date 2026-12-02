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
// jpackage org.allbinary.business.init.db
// jclass DbInitInfo extends DbConnectionInfo
// jfield DbInitInfo commonStrings directory httpData GET_URL PACKAGE initFileName hasRead
var DbInitInfo__sinit int64 = 0
func DbInitInfo__clinit() int64 {
	if (DbInitInfo__sinit != 0) {
		return 0
	}
	DbInitInfo__sinit = 1
	DbConnectionInfo__clinit()
	return 0
	return 0
}
func DbInitInfo__initFields(this int64) int64 {
	DbInitInfo__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__uset_httpData(this, HttpData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__uset_GET_URL(this, jr_literal(&jls_b008e0ee454a, "getUrl"))
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__uset_PACKAGE(this, jgetf_DBINITPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__uset_hasRead(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DbInitInfo__init_2(this int64, p_initFileName int64, p_read int64) int64 {
	var l_initFileName int64 = p_initFileName
	_ = l_initFileName
	var l_read int64 = p_read
	_ = l_read
	DbConnectionInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__initFields(this)
	DbInitInfo__uset_initFileName(this, l_initFileName)
	if jt(l_read) {
		jm_updateIfNeeded_0(this)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setHasRead_1__hZ(this, 1)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func DbInitInfo__new_2(p_initFileName int64, p_read int64) int64 {
	DbInitInfo__clinit()
	var this int64 = jnew(jcid_DbInitInfo, jsize_DbInitInfo)
	_ = this
	DbInitInfo__init_2(this, p_initFileName, p_read)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DbInitInfo__m_getUrl_0(this int64) int64 {
	var l_url int64 = DbConnectionInfo__m_getUrl_0(this)
	_ = l_url
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
		PreLogUtil__s_put_3__hSOS(jr_concat(jgetf_URL_LABEL(DbInitInfo__uget_httpData(this)), l_url), this, DbInitInfo__uget_GET_URL(this))
		if (jexc != 0) {
			return 0
		}
	}
	return l_url
	return 0
	return 0
}
func DbInitInfo__m_write_0(this int64) int64 {
	var l_PATH int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), DbInitInfo__uget_PACKAGE(this)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_PATH
	if (jexc != 0) {
		return 0
	}
	jm_create_1__hO(DbInitInfo__uget_directory(this), l_PATH)
	if (jexc != 0) {
		return 0
	}
	var l_FILEABPATH int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), DbInitInfo__uget_PACKAGE(this)), DbInitInfo__uget_initFileName(this))
	_ = l_FILEABPATH
	if (jexc != 0) {
		return 0
	}
	for {
		var l_newFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_FILEABPATH)
		_ = l_newFile
		if (jexc != 0) {
			break
		}
		jm_createNewFile_0(l_newFile)
		if (jexc != 0) {
			break
		}
		var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_newFile)
		_ = l_dataOutputStream
		if (jexc != 0) {
			break
		}
		for {
			var l_cryptedJdbcDriver int64 = jm_getBytes_0(jm_encrypt_1__hU(WeakCrypt__new_1(1), jm_getJdbcDriver_0(this)))
			_ = l_cryptedJdbcDriver
			if (jexc != 0) {
				break
			}
			var l_cryptedName int64 = jm_getBytes_0(jm_encrypt_1__hS(WeakCrypt__new_1(2), jm_getName_0(this)))
			_ = l_cryptedName
			if (jexc != 0) {
				break
			}
			var l_cryptedUserName int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(3), jm_getUserName_0(this)))
			_ = l_cryptedUserName
			if (jexc != 0) {
				break
			}
			var l_cryptedPassword int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(4), jm_getPassword_0(this)))
			_ = l_cryptedPassword
			if (jexc != 0) {
				break
			}
			var l_cryptedSchema int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(5), jm_getSchema_0(this)))
			_ = l_cryptedSchema
			if (jexc != 0) {
				break
			}
			var l_cryptedServer int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(6), jm_getServer_0(this)))
			_ = l_cryptedServer
			if (jexc != 0) {
				break
			}
			var l_cryptedPort int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(7), jm_getPort_0(this)))
			_ = l_cryptedPort
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedJdbcDriver))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedName))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedUserName))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedPassword))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedSchema))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedServer))
			if (jexc != 0) {
				break
			}
			jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedPort))
			if (jexc != 0) {
				break
			}
			DbInitInfo__uset_hasRead(this, 0)
			break
		}
		{
			var jsave_N73701 int64 = jexc
			_ = jsave_N73701
			jexc = 0
			jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
			if (jexc != 0) {
				break
			}
			if (jexc == 0) {
				jexc = jsave_N73701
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSOSU(jr_concat(jr_literal(&jls_a0fa309197b2, "Failed Write: "), jm_toString_0(l_FILEABPATH)), this, jr_literal(&jls_7bdea6580762, "write"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DbInitInfo__m_load_0(this int64) int64 {
	var l_FILEABPATH int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), DbInitInfo__uget_PACKAGE(this)), DbInitInfo__uget_initFileName(this))
	_ = l_FILEABPATH
	if (jexc != 0) {
		return 0
	}
	for {
		var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_FILEABPATH)
		_ = l_file
		if (jexc != 0) {
			break
		}
		if jt(jm_isFile_0(l_file)) {
			var l_iFile int64 = AbFileInputStream__s_createFromAbFile_1__hO(l_file)
			_ = l_iFile
			if (jexc != 0) {
				break
			}
			var l_iData int64 = AbDataInputStream__new_1(l_iFile)
			_ = l_iData
			if (jexc != 0) {
				break
			}
			for {
				var l_decryptedJdbcDriver int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedJdbcDriver
				if (jexc != 0) {
					break
				}
				var l_decryptedName int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedName
				if (jexc != 0) {
					break
				}
				var l_decryptedUserName int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedUserName
				if (jexc != 0) {
					break
				}
				var l_decryptedPassword int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedPassword
				if (jexc != 0) {
					break
				}
				var l_decryptedSchema int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedSchema
				if (jexc != 0) {
					break
				}
				var l_decryptedServer int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedServer
				if (jexc != 0) {
					break
				}
				var l_decryptedPort int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
				_ = l_decryptedPort
				if (jexc != 0) {
					break
				}
				jm_setJdbcDriver_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(1), l_decryptedJdbcDriver))
				if (jexc != 0) {
					break
				}
				jm_setName_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(2), l_decryptedName))
				if (jexc != 0) {
					break
				}
				jm_setUserName_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(3), l_decryptedUserName))
				if (jexc != 0) {
					break
				}
				jm_setPassword_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(4), l_decryptedPassword))
				if (jexc != 0) {
					break
				}
				jm_setSchema_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(5), l_decryptedSchema))
				if (jexc != 0) {
					break
				}
				jm_setServer_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(6), l_decryptedServer))
				if (jexc != 0) {
					break
				}
				jm_setPort_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(7), l_decryptedPort))
				if (jexc != 0) {
					break
				}
				var l_stringUtil int64 = StringUtil__s_getInstance_0()
				_ = l_stringUtil
				if (jexc != 0) {
					break
				}
				break
			}
			{
				var jsave_N75381 int64 = jexc
				_ = jsave_N75381
				jexc = 0
				jm_close_1__hO(StreamUtil__s_getInstance_0(), l_iData)
				if (jexc != 0) {
					break
				}
				if (jexc == 0) {
					jexc = jsave_N75381
				}
			}
			if (jexc != 0) {
				break
			}
		} else {
			DbInitInfo__uset_hasRead(this, 0)
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_215998d2b007, "Not a File - Failed Loading: "), jm_toString_0(l_FILEABPATH)), this, jgetf_LOAD(DbInitInfo__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSOSU(jr_concat(jr_literal(&jls_62f826bd4d18, "Failed Loading: "), jm_toString_0(l_FILEABPATH)), this, jgetf_LOAD(DbInitInfo__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DbInitInfo__m_setHasRead_1__pZ(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	DbInitInfo__uset_hasRead(this, l_value)
	return 0
	return 0
}
func DbInitInfo__m_updateIfNeeded_0(this int64) int64 {
	for {
		if jt(jnot(DbInitInfo__uget_hasRead(this))) {
			DbInitInfo__uset_hasRead(this, 1)
			jm_load_0(this)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(DbInitInfo__uget_commonStrings(this)), this, jr_literal(&jls_1e1d6e5f7814, "updateIfNeeded"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DbInitInfo__m_getName_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
		PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), DbConnectionInfo__m_getName_0(this)), this, jr_literal(&jls_6c74d7d226ea, "getName"))
		if (jexc != 0) {
			return 0
		}
	}
	return DbConnectionInfo__m_getName_0(this)
	return 0
	return 0
}
func DbInitInfo__m_getUserName_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
		PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), jr_strOf(DbConnectionInfo__m_getUserName_0(this))), this, jr_literal(&jls_2d83e1e28449, "getUserName"))
		if (jexc != 0) {
			return 0
		}
	}
	return DbConnectionInfo__m_getUserName_0(this)
	return 0
	return 0
}
func DbInitInfo__m_getPassword_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return DbConnectionInfo__m_getPassword_0(this)
	return 0
	return 0
}
func DbInitInfo__m_getSchema_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return DbConnectionInfo__m_getSchema_0(this)
	return 0
	return 0
}
func DbInitInfo__m_getServer_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return DbConnectionInfo__m_getServer_0(this)
	return 0
	return 0
}
func DbInitInfo__m_getPort_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return DbConnectionInfo__m_getPort_0(this)
	return 0
	return 0
}
var jls_b008e0ee454a int64 = 0
var jls_a0fa309197b2 int64 = 0
var jls_7bdea6580762 int64 = 0
var jls_215998d2b007 int64 = 0
var jls_62f826bd4d18 int64 = 0
var jls_1e1d6e5f7814 int64 = 0
var jls_06c189f44fdc int64 = 0
var jls_6c74d7d226ea int64 = 0
var jls_2d83e1e28449 int64 = 0

