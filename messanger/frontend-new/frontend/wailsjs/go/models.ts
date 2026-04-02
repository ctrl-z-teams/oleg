export namespace models {
	
	export class User {
	    id: string;
	    username: string;
	    email: string;
	    displayName: string;
	    bio: string;
	    avatarUrl: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.displayName = source["displayName"];
	        this.bio = source["bio"];
	        this.avatarUrl = source["avatarUrl"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class AuthResponse {
	    accessToken: string;
	    user?: User;
	
	    static createFrom(source: any = {}) {
	        return new AuthResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accessToken = source["accessToken"];
	        this.user = this.convertValues(source["user"], User);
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
	export class Message {
	    id: string;
	    conversationId: string;
	    senderId: string;
	    contentType: string;
	    textContent: string;
	    fileName: string;
	    fileUrl: string;
	    fileSize: number;
	    checkerComment: string;
	    createdAt: number;
	    validationError: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.conversationId = source["conversationId"];
	        this.senderId = source["senderId"];
	        this.contentType = source["contentType"];
	        this.textContent = source["textContent"];
	        this.fileName = source["fileName"];
	        this.fileUrl = source["fileUrl"];
	        this.fileSize = source["fileSize"];
	        this.checkerComment = source["checkerComment"];
	        this.createdAt = source["createdAt"];
	        this.validationError = source["validationError"];
	    }
	}
	export class Conversation {
	    id: string;
	    participants: User[];
	    lastMessage?: Message;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Conversation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.participants = this.convertValues(source["participants"], User);
	        this.lastMessage = this.convertValues(source["lastMessage"], Message);
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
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

