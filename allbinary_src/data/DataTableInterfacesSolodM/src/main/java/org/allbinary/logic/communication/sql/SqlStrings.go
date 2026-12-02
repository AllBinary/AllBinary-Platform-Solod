// Generated Code Do Not Modify
// jpackage org.allbinary.logic.communication.sql
// jclass SqlStrings extends Object
// jfield SqlStrings CREATE_DATABASE DROP_TABLE CREATE_TABLE START SELECT FROM SELECT_ALL WHERE AND UPDATE SET SELECT_ALL_FROM DELETE LIKE_QUOTE INSERT_INTO VALUES ORDER_BY COUNT ASC DESC PRIMARY_KEY END EQUAL_QUOTE CLOSE_QUOTE EQUAL_QUOTE_NO_SPACE ESCAPE DOUBLE_ESCAPE MORE_THAN_QUOTE LESS_THAN_QUOTE SINGLE_QUOTE_COMMA_SEP ID SQL_STATEMENT_LABEL COLUMN_VALUE CREATE_RETURN FIELD_VALUE
var SqlStrings__sinit int64 = 0
var SqlStrings__sv_instance int64 = 0
func SqlStrings__sget_instance() int64 {
	SqlStrings__clinit()
	return SqlStrings__sv_instance
	return 0
}
func SqlStrings__sset_instance(v int64) int64 {
	SqlStrings__clinit()
	SqlStrings__sv_instance = v
	return v
	return 0
}
func SqlStrings__clinit() int64 {
	if (SqlStrings__sinit != 0) {
		return 0
	}
	SqlStrings__sinit = 1
	Object__clinit()
	SqlStrings__sv_instance = SqlStrings__new_0()
	return 0
	return 0
}
func SqlStrings__initFields(this int64) int64 {
	SqlStrings__uset_CREATE_DATABASE(this, jr_literal(&jls_4f0c7ed3b36d, "CREATE DATABASE "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_DROP_TABLE(this, jr_literal(&jls_17d66b039575, "DROP TABLE "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_CREATE_TABLE(this, jr_literal(&jls_ba6d701d5b97, "CREATE TABLE "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_START(this, jr_literal(&jls_b7eb58f76abd, " ("))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SELECT(this, jr_literal(&jls_2c46d4b6b84d, "SELECT "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_FROM(this, jr_literal(&jls_6f4cca6a3475, " FROM "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SELECT_ALL(this, jr_literal(&jls_e41e2c2d7404, "SELECT *"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_WHERE(this, jr_literal(&jls_77de99802c5f, " WHERE "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_AND(this, jr_literal(&jls_691f3e5d5beb, " AND "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_UPDATE(this, jr_literal(&jls_5ef47a799da1, "UPDATE "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SET(this, jr_literal(&jls_d19d77d59471, " SET "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SELECT_ALL_FROM(this, jr_concat(SqlStrings__uget_SELECT_ALL(this), SqlStrings__uget_FROM(this)))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_DELETE(this, jr_literal(&jls_be6932cd35d3, "DELETE"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_LIKE_QUOTE(this, jr_literal(&jls_d68ffc021d6b, " LIKE \""))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_INSERT_INTO(this, jr_literal(&jls_f614ac67032a, "INSERT INTO "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_VALUES(this, jr_literal(&jls_96c8c35ce61b, " VALUES ('"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_ORDER_BY(this, jr_literal(&jls_233d7d99bf56, "ORDER BY"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_COUNT(this, jr_literal(&jls_b47bb30d80e3, "COUNT("))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_ASC(this, jr_literal(&jls_b1b0fa17003b, "ASC"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_DESC(this, jr_literal(&jls_0165ccabe7b8, "DESC"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_PRIMARY_KEY(this, jr_literal(&jls_cb4b2b6cc1cf, "PRIMARY KEY("))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_END(this, jr_literal(&jls_a05b8c6ef11f, ") )"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_EQUAL_QUOTE(this, jr_literal(&jls_acc1c9d84d09, " = \""))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_CLOSE_QUOTE(this, jgetf_QUOTE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_EQUAL_QUOTE_NO_SPACE(this, jr_literal(&jls_d923f13ec2bc, "=\""))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_ESCAPE(this, jr_literal(&jls_6ed588b9846e, "\\"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_DOUBLE_ESCAPE(this, jr_literal(&jls_d426ad5a7fde, "\\\\"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_MORE_THAN_QUOTE(this, jr_literal(&jls_539fdfc902bd, " > \""))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_LESS_THAN_QUOTE(this, jr_literal(&jls_d6fc9cbce58c, " < \""))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SINGLE_QUOTE_COMMA_SEP(this, jr_literal(&jls_8348a21edd94, "','"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_ID(this, jr_literal(&jls_51f5edcd0dab, "ID"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_SQL_STATEMENT_LABEL(this, jr_literal(&jls_a9557c0241a8, "SQL Statement: "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_COLUMN_VALUE(this, jr_literal(&jls_9c1b6ac7fdc3, "\x0aColumn Value: "))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_CREATE_RETURN(this, jr_literal(&jls_dd36f1627cb7, " Created Successfully"))
	if (jexc != 0) {
		return 0
	}
	SqlStrings__uset_FIELD_VALUE(this, jr_literal(&jls_daefb1ae5e58, "\x0aField Value: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SqlStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SqlStrings__initFields(this)
	return 0
}
func SqlStrings__new_0() int64 {
	SqlStrings__clinit()
	var this int64 = jnew(jcid_SqlStrings, jsize_SqlStrings)
	_ = this
	SqlStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SqlStrings__s_getInstance_0() int64 {
	SqlStrings__clinit()
	return SqlStrings__sget_instance()
	return 0
	return 0
}
var jls_4f0c7ed3b36d int64 = 0
var jls_17d66b039575 int64 = 0
var jls_ba6d701d5b97 int64 = 0
var jls_b7eb58f76abd int64 = 0
var jls_2c46d4b6b84d int64 = 0
var jls_6f4cca6a3475 int64 = 0
var jls_e41e2c2d7404 int64 = 0
var jls_77de99802c5f int64 = 0
var jls_691f3e5d5beb int64 = 0
var jls_5ef47a799da1 int64 = 0
var jls_d19d77d59471 int64 = 0
var jls_be6932cd35d3 int64 = 0
var jls_d68ffc021d6b int64 = 0
var jls_f614ac67032a int64 = 0
var jls_96c8c35ce61b int64 = 0
var jls_233d7d99bf56 int64 = 0
var jls_b47bb30d80e3 int64 = 0
var jls_b1b0fa17003b int64 = 0
var jls_0165ccabe7b8 int64 = 0
var jls_cb4b2b6cc1cf int64 = 0
var jls_a05b8c6ef11f int64 = 0
var jls_acc1c9d84d09 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_6ed588b9846e int64 = 0
var jls_d426ad5a7fde int64 = 0
var jls_539fdfc902bd int64 = 0
var jls_d6fc9cbce58c int64 = 0
var jls_8348a21edd94 int64 = 0
var jls_51f5edcd0dab int64 = 0
var jls_a9557c0241a8 int64 = 0
var jls_9c1b6ac7fdc3 int64 = 0
var jls_dd36f1627cb7 int64 = 0
var jls_daefb1ae5e58 int64 = 0

