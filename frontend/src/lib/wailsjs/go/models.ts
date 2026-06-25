export namespace types {
	
	export class Domain {
	    id: number[];
	    code: string;
	    name: string;
	    description: string;
	    bgColor: string;
	    fgColor: string;
	    phases: number[][];
	    numTasks: number;
	    draftTasks: number[][];
	    activeTasks: number[][];
	
	    static createFrom(source: any = {}) {
	        return new Domain(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.bgColor = source["bgColor"];
	        this.fgColor = source["fgColor"];
	        this.phases = source["phases"];
	        this.numTasks = source["numTasks"];
	        this.draftTasks = source["draftTasks"];
	        this.activeTasks = source["activeTasks"];
	    }
	}
	export class DomainSpec {
	    code: string;
	    name: string;
	    description: string;
	    bgColor: string;
	    fgColor: string;
	
	    static createFrom(source: any = {}) {
	        return new DomainSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.bgColor = source["bgColor"];
	        this.fgColor = source["fgColor"];
	    }
	}
	export class Phase {
	    id: number[];
	    domainId: number[];
	    index: number;
	    description: string;
	    status: string;
	    // Go type: time
	    startDate: any;
	    // Go type: time
	    endDate: any;
	    numTasks: number;
	    draftTasks: number[][];
	    activeTasks: number[][];
	    completedTasks: number[][];
	
	    static createFrom(source: any = {}) {
	        return new Phase(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.domainId = source["domainId"];
	        this.index = source["index"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.startDate = this.convertValues(source["startDate"], null);
	        this.endDate = this.convertValues(source["endDate"], null);
	        this.numTasks = source["numTasks"];
	        this.draftTasks = source["draftTasks"];
	        this.activeTasks = source["activeTasks"];
	        this.completedTasks = source["completedTasks"];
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
	export class PhaseSpec {
	    domainId: number[];
	    description: string;
	    // Go type: time
	    startDate: any;
	    // Go type: time
	    endDate: any;
	
	    static createFrom(source: any = {}) {
	        return new PhaseSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domainId = source["domainId"];
	        this.description = source["description"];
	        this.startDate = this.convertValues(source["startDate"], null);
	        this.endDate = this.convertValues(source["endDate"], null);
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
	export class Task {
	    id: number[];
	    phaseId: number[];
	    index: number;
	    name: string;
	    description: string;
	    status: string;
	    // Go type: time
	    startDate: any;
	    // Go type: time
	    endDate: any;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.phaseId = source["phaseId"];
	        this.index = source["index"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.startDate = this.convertValues(source["startDate"], null);
	        this.endDate = this.convertValues(source["endDate"], null);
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
	export class TaskSpec {
	    phaseId: number[];
	    name: string;
	    description: string;
	    status: string;
	    // Go type: time
	    startDate: any;
	    // Go type: time
	    endDate: any;
	
	    static createFrom(source: any = {}) {
	        return new TaskSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phaseId = source["phaseId"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.status = source["status"];
	        this.startDate = this.convertValues(source["startDate"], null);
	        this.endDate = this.convertValues(source["endDate"], null);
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

