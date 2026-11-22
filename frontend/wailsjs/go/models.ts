export namespace main {
	
	export class IssueDetails {
	    summary: string;
	    originalEstimate: string;
	    remainingEstimate: string;
	
	    static createFrom(source: any = {}) {
	        return new IssueDetails(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	        this.originalEstimate = source["originalEstimate"];
	        this.remainingEstimate = source["remainingEstimate"];
	    }
	}
	export class JiraUser {
	    key: string;
	    displayName: string;
	    emailAddress: string;
	    avatarUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new JiraUser(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.displayName = source["displayName"];
	        this.emailAddress = source["emailAddress"];
	        this.avatarUrl = source["avatarUrl"];
	    }
	}
	export class LogWorkInput {
	    issueKey: string;
	    worklogId: string;
	    date: string;
	    timeSpent: string;
	    comment: string;
	
	    static createFrom(source: any = {}) {
	        return new LogWorkInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.issueKey = source["issueKey"];
	        this.worklogId = source["worklogId"];
	        this.date = source["date"];
	        this.timeSpent = source["timeSpent"];
	        this.comment = source["comment"];
	    }
	}
	export class WorklogCell {
	    hours: string;
	    worklogId?: string;
	    comment?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorklogCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hours = source["hours"];
	        this.worklogId = source["worklogId"];
	        this.comment = source["comment"];
	    }
	}
	export class TimesheetRow {
	    issueKey: string;
	    summary: string;
	    resolved: boolean;
	    remainingEstimateSeconds: number;
	    logs: Record<string, WorklogCell>;
	
	    static createFrom(source: any = {}) {
	        return new TimesheetRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.issueKey = source["issueKey"];
	        this.summary = source["summary"];
	        this.resolved = source["resolved"];
	        this.remainingEstimateSeconds = source["remainingEstimateSeconds"];
	        this.logs = this.convertValues(source["logs"], WorklogCell, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

