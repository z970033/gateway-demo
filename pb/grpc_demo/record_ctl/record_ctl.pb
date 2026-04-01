
ë
+proto/grpc_demo/record_ctl/record_ctl.proto
record_ctl"
GetBaseRequest"=
GetBaseResponse*
data (2.record_ctl.RecordDataRdata"ó

RecordDataI
directories (2'.record_ctl.RecordData.DirectoriesEntryRdirectories5
record_func (2.record_ctl.TreeNodeR
recordFunc!
current_lang (	RcurrentLang
date (	Rdate
cdn (	Rcdn>
DirectoriesEntry
key (	Rkey
value (	Rvalue:8"Z
TreeNode
item (	Ritem
name (	Rname&
sub (2.record_ctl.TreeNodeRsub"ò
GetRecordRequest

start_date (	R	startDate
end_date (	RendDate
func (Rfunc
item (	Ritem
operator (	Roperator
operator_ip (	R
operatorIp
page (Rpage
	page_size (RpageSize
hall_id	 (RhallId
	target_id
 (RtargetId"B
GetRecordResponse-
data (2.record_ctl.GetRecordDataRdata"\
GetRecordData*
list (2.record_ctl.RecordItemRlist
total_count (R
totalCount"Ü

RecordItem
	date_time (	RdateTime
item (	Ritem
content (	Rcontent
exist (Rexist
operator (	Roperator
operator_ip (	R
operatorIp=
content_sub (2.record_ctl.RecordContentSubR
contentSub
	target_id (	RtargetId"Y
RecordContentSub
title (	Rtitle/
sub (2.record_ctl.RecordContentNodeRsub"≤
RecordContentNode
style (	Rstyle
name (	Rname
before (	Rbefore
after (	Rafter
other (	Rother/
sub (2.record_ctl.RecordContentNodeRsub2ù
RecordServiceB
GetBase.record_ctl.GetBaseRequest.record_ctl.GetBaseResponseH
	GetRecord.record_ctl.GetRecordRequest.record_ctl.GetRecordResponseBZ./pb/record/ctlbproto3