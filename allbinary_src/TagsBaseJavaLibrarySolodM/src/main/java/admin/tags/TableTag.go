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
// jpackage admin.tags
// jclass TableTag extends PropertiesTag
// jfield TableTag logUtil enabled tagHelperFactoryInterface tagRequestHelperFactoryInterface requestObject current total
var TableTag__sinit int64 = 0
func TableTag__clinit() int64 {
	if (TableTag__sinit != 0) {
		return 0
	}
	TableTag__sinit = 1
	PropertiesTag__clinit()
	return 0
	return 0
}
func TableTag__initFields(this int64) int64 {
	TableTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__init_0(this int64) int64 {
	PropertiesTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TableTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TableTag__uget_logUtil(this), jgetf_START(TableTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TableTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TableTag__new_0() int64 {
	TableTag__clinit()
	var this int64 = jnew(jcid_TableTag, jsize_TableTag)
	_ = this
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TableTag__m_setIsSelected_1__pS(this int64, p_enabled int64) int64 {
	var l_enabled int64 = p_enabled
	_ = l_enabled
	TableTag__uset_enabled(this, l_enabled)
	return 0
	return 0
}
func TableTag__m_isEnabled_0(this int64) int64 {
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), TableTag__uget_enabled(this)))) {
		if jt(jb((jt(jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), TableTag__uget_enabled(this))) || jt(jb((jm_compareTo_1__hS(TableTag__uget_enabled(this), jr_literal(&jls_2474562e354c, "on")) == 0)))))) {
			return 1
		}
	}
	return 0
	return 0
	return 0
}
func TableTag__m_setTagHelperFactory_1__pO(this int64, p_tagHelperFactoryInterface int64) int64 {
	var l_tagHelperFactoryInterface int64 = p_tagHelperFactoryInterface
	_ = l_tagHelperFactoryInterface
	TableTag__uset_tagHelperFactoryInterface(this, l_tagHelperFactoryInterface)
	return 0
	return 0
}
func TableTag__m_getTagHelperFactoryInterface_0(this int64) int64 {
	return TableTag__uget_tagHelperFactoryInterface(this)
	return 0
	return 0
}
func TableTag__m_setTagRequestHelperFactory_1__pO(this int64, p_tagHelperFactoryInterface int64) int64 {
	var l_tagHelperFactoryInterface int64 = p_tagHelperFactoryInterface
	_ = l_tagHelperFactoryInterface
	TableTag__uset_tagRequestHelperFactoryInterface(this, l_tagHelperFactoryInterface)
	return 0
	return 0
}
func TableTag__m_getTagRequestHelperFactoryInterface_0(this int64) int64 {
	return TableTag__uget_tagRequestHelperFactoryInterface(this)
	return 0
	return 0
}
func TableTag__m_setCurrent_1__pO(this int64, p_current int64) int64 {
	var l_current int64 = p_current
	_ = l_current
	TableTag__uset_current(this, l_current)
	return 0
	return 0
}
func TableTag__m_getCurrent_0(this int64) int64 {
	return TableTag__uget_current(this)
	return 0
	return 0
}
func TableTag__m_setTotal_1__pO(this int64, p_total int64) int64 {
	var l_total int64 = p_total
	_ = l_total
	TableTag__uset_total(this, l_total)
	return 0
	return 0
}
func TableTag__m_getTotal_0(this int64) int64 {
	return TableTag__uget_total(this)
	return 0
	return 0
}
func TableTag__m_drop_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), TableTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_352dce70595c, "drop"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_36f88c344ab9, "Failed to drop table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jgetf_DROP(TableTag__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_create_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), TableTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_8fc7d2a8450c, "create"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_67466e628768, "Failed to create table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_restore_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), TableTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_e047f1998e40, "restore"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_360090edc7b3, "Failed to restore backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_backup_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), TableTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_d491df69842d, "backup"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_14fb5d966444, "Failed to make backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_insert_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(TableTag__uget_requestObject(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_67d0156b6733, "insert"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, TableTag__uget_requestObject(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_1ddbada7148a, "Failed to insert")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_delete_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(TableTag__uget_requestObject(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_delete(TableTag__uget_commonStrings(this)), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, TableTag__uget_requestObject(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_2a41ac1e8c6a, "Failed to delete")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_update_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(TableTag__uget_requestObject(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_d6b2337271d4, "update"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, TableTag__uget_requestObject(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_a7bd59839ab8, "Failed to update")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TableTag__uget_logUtil(this), jgetf_EXCEPTION(TableTag__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TableTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_request int64 = jm_getRequest_0(TableTag__uget_pageContext(this))
			_ = l_request
			if (jexc != 0) {
				break
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_abbdd14eff5e, "TableTag Helper: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(jm_getTagHelperFactoryInterface_0(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6713935e1579, " Request URI: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getRequestURI_0(l_request))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(TableTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(TableTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_getTagRequestHelperFactoryInterface_0(this) != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(TableTag__uget_logUtil(this), jr_concat(jr_literal(&jls_3eab95ee7db6, "TableTag RequestHelper: "), jr_classNameOf(jm_getTagRequestHelperFactoryInterface_0(this))), this, jgetf_DO_START_TAG(TableTag__uget_tagStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(TableTag__uget_logUtil(this), jr_literal(&jls_948b65f3ffa2, "TableTag RequestHelper: null"), this, jgetf_DO_START_TAG(TableTag__uget_tagStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TableTag__uget_logUtil(this), jr_concat(jr_literal(&jls_50b6fe1f11f1, "TableTag this.getCommand(): "), jr_strOf(jm_getCommand_0(this))), this, jgetf_DO_START_TAG(TableTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jm_getCommand_0(this) != 0))) {
				if jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(TableTag__uget_commonStrings(this))) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT_INTO(SqlStrings__s_getInstance_0())) == 0)))))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(TableTag__uget_commonStrings(this))) == 0)))))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(TableTag__uget_commonStrings(this))) == 0)))))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(SqlStrings__s_getInstance_0())) == 0)))))) {
					TableTag__uset_requestObject(this, jm_getInstance_2__hUU(jm_getTagRequestHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), TableTag__uget_pageContext(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(TableTag__uget_commonStrings(this))) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT_INTO(SqlStrings__s_getInstance_0())) == 0)))))) {
					jm_insert_0(this)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(TableTag__uget_commonStrings(this))) == 0))) {
					jm_delete_0(this)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(TableTag__uget_commonStrings(this))) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(SqlStrings__s_getInstance_0())) == 0)))))) {
					jm_update_0(this)
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_BACKUP()) == 0))) {
					var l_output int64 = jm_backup_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
					return TableTag__uget_SKIP_BODY(this)
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_RESTORE()) == 0))) {
					jm_put_2__hSO(jm_getPropertiesHashMap_0(this), jr_literal(&jls_a3b445a9a9ee, "current"), jm_getCurrent_0(this))
					if (jexc != 0) {
						break
					}
					jm_put_2__hSO(jm_getPropertiesHashMap_0(this), jr_literal(&jls_d6f0a25451b7, "total"), jm_getTotal_0(this))
					if (jexc != 0) {
						break
					}
					var l_output int64 = jm_restore_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
					return TableTag__uget_SKIP_BODY(this)
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DROP(TableTag__uget_commonStrings(this))) == 0))) {
					var l_output int64 = jm_drop_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
					return TableTag__uget_SKIP_BODY(this)
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_CREATE(TableTag__uget_commonStrings(this))) == 0))) {
					var l_output int64 = jm_create_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
					return TableTag__uget_SKIP_BODY(this)
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(TableTag__uget_commonStrings(this))) == 0))) {
					var l_output int64 = jm_insert_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(TableTag__uget_commonStrings(this))) == 0))) {
					var l_output int64 = jm_delete_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(TableTag__uget_commonStrings(this))) == 0))) {
					var l_output int64 = jm_update_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(TableTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
						if (jexc != 0) {
							break
						}
					}
				}
			}
		}
		return TableTag__uget_EVAL_BODY_INCLUDE(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(TableTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TableTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(TableTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TableTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2474562e354c int64 = 0
var jls_352dce70595c int64 = 0
var jls_36f88c344ab9 int64 = 0
var jls_8fc7d2a8450c int64 = 0
var jls_67466e628768 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_e047f1998e40 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_d491df69842d int64 = 0
var jls_14fb5d966444 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_67d0156b6733 int64 = 0
var jls_1ddbada7148a int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_2a41ac1e8c6a int64 = 0
var jls_096090baca91 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_a7bd59839ab8 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_abbdd14eff5e int64 = 0
var jls_6713935e1579 int64 = 0
var jls_3eab95ee7db6 int64 = 0
var jls_948b65f3ffa2 int64 = 0
var jls_50b6fe1f11f1 int64 = 0
var jls_2cb5532ce722 int64 = 0
var jls_a3b445a9a9ee int64 = 0
var jls_d6f0a25451b7 int64 = 0

