export namespace main {
	
	export class AirportData {
	    airports: any[][];
	    runways: number[][];
	
	    static createFrom(source: any = {}) {
	        return new AirportData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.airports = source["airports"];
	        this.runways = source["runways"];
	    }
	}
	export class Frequency {
	    type: string;
	    mhz: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Frequency(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.mhz = source["mhz"];
	        this.name = source["name"];
	    }
	}
	export class AirportDetail {
	    elevationFt: number;
	    runways: string[];
	    frequencies: Frequency[];
	    country?: string;
	
	    static createFrom(source: any = {}) {
	        return new AirportDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.elevationFt = source["elevationFt"];
	        this.runways = source["runways"];
	        this.frequencies = this.convertValues(source["frequencies"], Frequency);
	        this.country = source["country"];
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
	export class AirportHit {
	    ident: string;
	    name: string;
	    lat: number;
	    lon: number;
	    distNm?: number;
	
	    static createFrom(source: any = {}) {
	        return new AirportHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.distNm = source["distNm"];
	    }
	}
	export class NavPoint {
	    kind: string;
	    ident: string;
	    name: string;
	    airport?: string;
	    lat: number;
	    lon: number;
	    freq?: string;
	    magVar?: number;
	
	    static createFrom(source: any = {}) {
	        return new NavPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.airport = source["airport"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.freq = source["freq"];
	        this.magVar = source["magVar"];
	    }
	}
	export class AirportInfo {
	    ident: string;
	    detail: AirportDetail;
	    vrps: NavPoint[];
	
	    static createFrom(source: any = {}) {
	        return new AirportInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.detail = this.convertValues(source["detail"], AirportDetail);
	        this.vrps = this.convertValues(source["vrps"], NavPoint);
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
	export class Approach {
	    runway: string;
	    kind: string;
	    ident: string;
	    freq?: string;
	    courseMag?: number;
	    course: number;
	    glideDeg?: number;
	
	    static createFrom(source: any = {}) {
	        return new Approach(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runway = source["runway"];
	        this.kind = source["kind"];
	        this.ident = source["ident"];
	        this.freq = source["freq"];
	        this.courseMag = source["courseMag"];
	        this.course = source["course"];
	        this.glideDeg = source["glideDeg"];
	    }
	}
	export class ParkingSpot {
	    name: string;
	    type: string;
	    x: number;
	    y: number;
	    heading: number;
	
	    static createFrom(source: any = {}) {
	        return new ParkingSpot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.heading = source["heading"];
	    }
	}
	export class TaxiEdge {
	    name: string;
	    a: number[];
	    b: number[];
	
	    static createFrom(source: any = {}) {
	        return new TaxiEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.a = source["a"];
	        this.b = source["b"];
	    }
	}
	export class LayoutRunwayEnd {
	    name: string;
	    x: number;
	    y: number;
	    headingTrue: number;
	    displacedM: number;
	    papiDeg?: number;
	
	    static createFrom(source: any = {}) {
	        return new LayoutRunwayEnd(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.headingTrue = source["headingTrue"];
	        this.displacedM = source["displacedM"];
	        this.papiDeg = source["papiDeg"];
	    }
	}
	export class LayoutRunway {
	    widthM: number;
	    lengthM: number;
	    surface: string;
	    ends: LayoutRunwayEnd[];
	
	    static createFrom(source: any = {}) {
	        return new LayoutRunway(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.widthM = source["widthM"];
	        this.lengthM = source["lengthM"];
	        this.surface = source["surface"];
	        this.ends = this.convertValues(source["ends"], LayoutRunwayEnd);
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
	export class AirportLayout {
	    ident: string;
	    name: string;
	    elevationFt: number;
	    lat: number;
	    lon: number;
	    magVar: number;
	    runways: LayoutRunway[];
	    pavement: number[][][][];
	    taxiways: TaxiEdge[];
	    parking: ParkingSpot[];
	    windsocks: number[][];
	    tower?: number[];
	    frequencies: Frequency[];
	    approaches: Approach[];
	
	    static createFrom(source: any = {}) {
	        return new AirportLayout(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.elevationFt = source["elevationFt"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.magVar = source["magVar"];
	        this.runways = this.convertValues(source["runways"], LayoutRunway);
	        this.pavement = source["pavement"];
	        this.taxiways = this.convertValues(source["taxiways"], TaxiEdge);
	        this.parking = this.convertValues(source["parking"], ParkingSpot);
	        this.windsocks = source["windsocks"];
	        this.tower = source["tower"];
	        this.frequencies = this.convertValues(source["frequencies"], Frequency);
	        this.approaches = this.convertValues(source["approaches"], Approach);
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
	export class Airspace {
	    name: string;
	    class: string;
	    lowerFt: number;
	    lowerGnd: boolean;
	    upperFt: number;
	    poly: number[][];
	
	    static createFrom(source: any = {}) {
	        return new Airspace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.class = source["class"];
	        this.lowerFt = source["lowerFt"];
	        this.lowerGnd = source["lowerGnd"];
	        this.upperFt = source["upperFt"];
	        this.poly = source["poly"];
	    }
	}
	
	export class ApproachRating {
	    time: number;
	    stableAt500: boolean;
	    atGate: string[];
	    warningsBelow: string[];
	    maxSinkFpm: number;
	    goAround: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ApproachRating(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.stableAt500 = source["stableAt500"];
	        this.atGate = source["atGate"];
	        this.warningsBelow = source["warningsBelow"];
	        this.maxSinkFpm = source["maxSinkFpm"];
	        this.goAround = source["goAround"];
	    }
	}
	export class AutoRouteRequest {
	    from: string;
	    to: string;
	    cruiseFt: number;
	    avoidControlled: boolean;
	    radioNav: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AutoRouteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.cruiseFt = source["cruiseFt"];
	        this.avoidControlled = source["avoidControlled"];
	        this.radioNav = source["radioNav"];
	    }
	}
	export class RouteWaypoint {
	    kind: string;
	    ident: string;
	    name: string;
	    lat: number;
	    lon: number;
	    altFt?: number;
	
	    static createFrom(source: any = {}) {
	        return new RouteWaypoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.altFt = source["altFt"];
	    }
	}
	export class AutoRouteResult {
	    waypoints: RouteWaypoint[];
	    distanceNm: number;
	    directNm: number;
	    notes: string[];
	
	    static createFrom(source: any = {}) {
	        return new AutoRouteResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.waypoints = this.convertValues(source["waypoints"], RouteWaypoint);
	        this.distanceNm = source["distanceNm"];
	        this.directNm = source["directNm"];
	        this.notes = source["notes"];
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
	export class BuddyStat {
	    callsign: string;
	    flights: number;
	    minutes: number;
	    last: number;
	
	    static createFrom(source: any = {}) {
	        return new BuddyStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.callsign = source["callsign"];
	        this.flights = source["flights"];
	        this.minutes = source["minutes"];
	        this.last = source["last"];
	    }
	}
	export class CheckItem {
	    id: string;
	    status: string;
	    title: string;
	    detail: string;
	    fix?: string;
	    action?: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.status = source["status"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.fix = source["fix"];
	        this.action = source["action"];
	    }
	}
	export class ChecklistCondition {
	    key: string;
	    op: string;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new ChecklistCondition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.op = source["op"];
	        this.value = source["value"];
	    }
	}
	export class ChecklistItem {
	    challenge: string;
	    response: string;
	    condition?: ChecklistCondition;
	
	    static createFrom(source: any = {}) {
	        return new ChecklistItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.challenge = source["challenge"];
	        this.response = source["response"];
	        this.condition = this.convertValues(source["condition"], ChecklistCondition);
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
	export class Checklist {
	    title: string;
	    items: ChecklistItem[];
	
	    static createFrom(source: any = {}) {
	        return new Checklist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], ChecklistItem);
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
	
	export class ChecklistFile {
	    icao: string;
	    source: string;
	    text: string;
	    lists: Checklist[];
	
	    static createFrom(source: any = {}) {
	        return new ChecklistFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.icao = source["icao"];
	        this.source = source["source"];
	        this.text = source["text"];
	        this.lists = this.convertValues(source["lists"], Checklist);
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
	
	export class ChooseXPlaneResult {
	    path: string;
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new ChooseXPlaneResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.warning = source["warning"];
	    }
	}
	export class CollectedSight {
	    id: string;
	    name: string;
	    kind: string;
	    lat: number;
	    lon: number;
	    links: number;
	    alongNm: number;
	    offNm: number;
	    wiki?: string;
	    image?: string;
	    seen: number;
	    flightId: string;
	    route: string;
	    times: number;
	
	    static createFrom(source: any = {}) {
	        return new CollectedSight(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.links = source["links"];
	        this.alongNm = source["alongNm"];
	        this.offNm = source["offNm"];
	        this.wiki = source["wiki"];
	        this.image = source["image"];
	        this.seen = source["seen"];
	        this.flightId = source["flightId"];
	        this.route = source["route"];
	        this.times = source["times"];
	    }
	}
	export class DatarefInfo {
	    kind: string;
	    name: string;
	    type: string;
	    writable: boolean;
	    units?: string;
	    description?: string;
	    category: string;
	
	    static createFrom(source: any = {}) {
	        return new DatarefInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.writable = source["writable"];
	        this.units = source["units"];
	        this.description = source["description"];
	        this.category = source["category"];
	    }
	}
	export class DestinationIdea {
	    ident: string;
	    name: string;
	    lat: number;
	    lon: number;
	    elevFt: number;
	    distanceNm: number;
	    bearingDeg: number;
	    flightMin: number;
	    blockMin: number;
	    runwayM: number;
	    tags: string[];
	    category?: string;
	    metar?: string;
	
	    static createFrom(source: any = {}) {
	        return new DestinationIdea(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.elevFt = source["elevFt"];
	        this.distanceNm = source["distanceNm"];
	        this.bearingDeg = source["bearingDeg"];
	        this.flightMin = source["flightMin"];
	        this.blockMin = source["blockMin"];
	        this.runwayM = source["runwayM"];
	        this.tags = source["tags"];
	        this.category = source["category"];
	        this.metar = source["metar"];
	    }
	}
	export class DestinationIdeas {
	    ideas: DestinationIdea[];
	    notes: string[];
	    sunset?: string;
	
	    static createFrom(source: any = {}) {
	        return new DestinationIdeas(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ideas = this.convertValues(source["ideas"], DestinationIdea);
	        this.notes = source["notes"];
	        this.sunset = source["sunset"];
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
	export class DestinationRequest {
	    from: string;
	    hours: number;
	    tasKt: number;
	    roundTrip: boolean;
	    minRunwayM: number;
	    seed: number;
	
	    static createFrom(source: any = {}) {
	        return new DestinationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.hours = source["hours"];
	        this.tasKt = source["tasKt"];
	        this.roundTrip = source["roundTrip"];
	        this.minRunwayM = source["minRunwayM"];
	        this.seed = source["seed"];
	    }
	}
	export class ExploredCountry {
	    iso3: string;
	    iso2: string;
	    name: string;
	    total: number;
	    visited: number;
	    overflown: number;
	
	    static createFrom(source: any = {}) {
	        return new ExploredCountry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.iso3 = source["iso3"];
	        this.iso2 = source["iso2"];
	        this.name = source["name"];
	        this.total = source["total"];
	        this.visited = source["visited"];
	        this.overflown = source["overflown"];
	    }
	}
	export class Explored {
	    flights: number;
	    areaKm2: number;
	    visited: number;
	    overflown: number;
	    countries: ExploredCountry[];
	    tracks: number[][][];
	    radiusNm: number;
	
	    static createFrom(source: any = {}) {
	        return new Explored(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.flights = source["flights"];
	        this.areaKm2 = source["areaKm2"];
	        this.visited = source["visited"];
	        this.overflown = source["overflown"];
	        this.countries = this.convertValues(source["countries"], ExploredCountry);
	        this.tracks = source["tracks"];
	        this.radiusNm = source["radiusNm"];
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
	
	export class Landing {
	    key: string;
	    own: boolean;
	    senderId: number;
	    time: number;
	    lat: number;
	    lon: number;
	    heading: number;
	    vsFpm: number;
	    peakG: number;
	    gsKt: number;
	    driftDeg: number;
	    bounces: number;
	    flareM: number;
	    touchAndGo: boolean;
	    icao: string;
	    callsign: string;
	    airport?: string;
	    runway?: string;
	    runwayLengthM?: number;
	    runwayWidthM?: number;
	    pastThrM?: number;
	    centerlineM?: number;
	    score: number;
	    verdict: string;
	    notes: string[];
	    approach?: ApproachRating;
	
	    static createFrom(source: any = {}) {
	        return new Landing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.own = source["own"];
	        this.senderId = source["senderId"];
	        this.time = source["time"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.heading = source["heading"];
	        this.vsFpm = source["vsFpm"];
	        this.peakG = source["peakG"];
	        this.gsKt = source["gsKt"];
	        this.driftDeg = source["driftDeg"];
	        this.bounces = source["bounces"];
	        this.flareM = source["flareM"];
	        this.touchAndGo = source["touchAndGo"];
	        this.icao = source["icao"];
	        this.callsign = source["callsign"];
	        this.airport = source["airport"];
	        this.runway = source["runway"];
	        this.runwayLengthM = source["runwayLengthM"];
	        this.runwayWidthM = source["runwayWidthM"];
	        this.pastThrM = source["pastThrM"];
	        this.centerlineM = source["centerlineM"];
	        this.score = source["score"];
	        this.verdict = source["verdict"];
	        this.notes = source["notes"];
	        this.approach = this.convertValues(source["approach"], ApproachRating);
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
	export class PeerTrack {
	    id: number;
	    callsign: string;
	    icao: string;
	    track: number[][];
	
	    static createFrom(source: any = {}) {
	        return new PeerTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.callsign = source["callsign"];
	        this.icao = source["icao"];
	        this.track = source["track"];
	    }
	}
	export class FlightEvent {
	    t: number;
	    kind: string;
	    label: string;
	    lat: number;
	    lon: number;
	
	    static createFrom(source: any = {}) {
	        return new FlightEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.t = source["t"];
	        this.kind = source["kind"];
	        this.label = source["label"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	    }
	}
	export class Flight {
	    id: string;
	    start: number;
	    end: number;
	    icao: string;
	    callsign: string;
	    departure: string;
	    arrival: string;
	    track: number[][];
	    events: FlightEvent[];
	    peers: PeerTrack[];
	    landings: Landing[];
	
	    static createFrom(source: any = {}) {
	        return new Flight(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.icao = source["icao"];
	        this.callsign = source["callsign"];
	        this.departure = source["departure"];
	        this.arrival = source["arrival"];
	        this.track = source["track"];
	        this.events = this.convertValues(source["events"], FlightEvent);
	        this.peers = this.convertValues(source["peers"], PeerTrack);
	        this.landings = this.convertValues(source["landings"], Landing);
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
	
	export class FlightSummary {
	    id: string;
	    start: number;
	    end: number;
	    icao: string;
	    callsign: string;
	    departure: string;
	    arrival: string;
	    airborneMin: number;
	    distanceNm: number;
	    maxAltFt: number;
	    landings: number;
	    bestScore: number;
	    peers: number;
	
	    static createFrom(source: any = {}) {
	        return new FlightSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.icao = source["icao"];
	        this.callsign = source["callsign"];
	        this.departure = source["departure"];
	        this.arrival = source["arrival"];
	        this.airborneMin = source["airborneMin"];
	        this.distanceNm = source["distanceNm"];
	        this.maxAltFt = source["maxAltFt"];
	        this.landings = source["landings"];
	        this.bestScore = source["bestScore"];
	        this.peers = source["peers"];
	    }
	}
	
	export class HistoricPoint {
	    name: string;
	    lat: number;
	    lon: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoricPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	    }
	}
	export class HistoricLeg {
	    from: string;
	    to: string;
	    title: string;
	    story: string;
	    tip: string;
	    cruiseFt?: number;
	    points?: HistoricPoint[];
	
	    static createFrom(source: any = {}) {
	        return new HistoricLeg(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.title = source["title"];
	        this.story = source["story"];
	        this.tip = source["tip"];
	        this.cruiseFt = source["cruiseFt"];
	        this.points = this.convertValues(source["points"], HistoricPoint);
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
	
	export class HistoricRoute {
	    id: string;
	    title: string;
	    era: string;
	    region: string;
	    summary: string;
	    intro: string;
	    aircraft: string;
	    cruiseFt: number;
	    legs: HistoricLeg[];
	    totalNm: number;
	    missing?: string[];
	
	    static createFrom(source: any = {}) {
	        return new HistoricRoute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.era = source["era"];
	        this.region = source["region"];
	        this.summary = source["summary"];
	        this.intro = source["intro"];
	        this.aircraft = source["aircraft"];
	        this.cruiseFt = source["cruiseFt"];
	        this.legs = this.convertValues(source["legs"], HistoricLeg);
	        this.totalNm = source["totalNm"];
	        this.missing = source["missing"];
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
	
	export class LandingBoard {
	    session: Landing[];
	    log: Landing[];
	
	    static createFrom(source: any = {}) {
	        return new LandingBoard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session = this.convertValues(source["session"], Landing);
	        this.log = this.convertValues(source["log"], Landing);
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
	
	
	export class LegWind {
	    dirDeg: number;
	    speedKt: number;
	    altFt: number;
	
	    static createFrom(source: any = {}) {
	        return new LegWind(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dirDeg = source["dirDeg"];
	        this.speedKt = source["speedKt"];
	        this.altFt = source["altFt"];
	    }
	}
	export class LogLinesResult {
	    lines: string[];
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new LogLinesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lines = source["lines"];
	        this.offset = source["offset"];
	    }
	}
	export class Milestone {
	    title: string;
	    detail: string;
	    date: number;
	    flightId: string;
	
	    static createFrom(source: any = {}) {
	        return new Milestone(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.date = source["date"];
	        this.flightId = source["flightId"];
	    }
	}
	export class VisitedAirport {
	    ident: string;
	    name: string;
	    lat: number;
	    lon: number;
	    visits: number;
	
	    static createFrom(source: any = {}) {
	        return new VisitedAirport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.visits = source["visits"];
	    }
	}
	export class LogbookTotals {
	    flights: number;
	    airborneMin: number;
	    distanceNm: number;
	    landings: number;
	    airports: number;
	    flightsTogether: number;
	    minTogether: number;
	    bestScore: number;
	    nightLandings: number;
	
	    static createFrom(source: any = {}) {
	        return new LogbookTotals(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.flights = source["flights"];
	        this.airborneMin = source["airborneMin"];
	        this.distanceNm = source["distanceNm"];
	        this.landings = source["landings"];
	        this.airports = source["airports"];
	        this.flightsTogether = source["flightsTogether"];
	        this.minTogether = source["minTogether"];
	        this.bestScore = source["bestScore"];
	        this.nightLandings = source["nightLandings"];
	    }
	}
	export class LogbookEntry {
	    id: string;
	    start: number;
	    icao: string;
	    departure: string;
	    arrival: string;
	    airborneMin: number;
	    distanceNm: number;
	    maxAltFt: number;
	    landings: number;
	    bestScore: number;
	    buddies: string[];
	    night: boolean;
	    track: number[][];
	
	    static createFrom(source: any = {}) {
	        return new LogbookEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.start = source["start"];
	        this.icao = source["icao"];
	        this.departure = source["departure"];
	        this.arrival = source["arrival"];
	        this.airborneMin = source["airborneMin"];
	        this.distanceNm = source["distanceNm"];
	        this.maxAltFt = source["maxAltFt"];
	        this.landings = source["landings"];
	        this.bestScore = source["bestScore"];
	        this.buddies = source["buddies"];
	        this.night = source["night"];
	        this.track = source["track"];
	    }
	}
	export class Logbook {
	    entries: LogbookEntry[];
	    totals: LogbookTotals;
	    buddies: BuddyStat[];
	    airports: VisitedAirport[];
	    milestones: Milestone[];
	
	    static createFrom(source: any = {}) {
	        return new Logbook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], LogbookEntry);
	        this.totals = this.convertValues(source["totals"], LogbookTotals);
	        this.buddies = this.convertValues(source["buddies"], BuddyStat);
	        this.airports = this.convertValues(source["airports"], VisitedAirport);
	        this.milestones = this.convertValues(source["milestones"], Milestone);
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
	
	
	
	export class MiniMapSettings {
	    corner: string;
	    size: string;
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new MiniMapSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.corner = source["corner"];
	        this.size = source["size"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class NavData {
	    points: NavPoint[];
	
	    static createFrom(source: any = {}) {
	        return new NavData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], NavPoint);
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
	
	export class SavedServer {
	    label: string;
	    hostPort: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.hostPort = source["hostPort"];
	    }
	}
	export class OnboardingState {
	    needed: boolean;
	    xplanePath: string;
	    found: string[];
	    installed: string;
	    newer: boolean;
	    available: string;
	    callsign: string;
	    servers: SavedServer[];
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OnboardingState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.needed = source["needed"];
	        this.xplanePath = source["xplanePath"];
	        this.found = source["found"];
	        this.installed = source["installed"];
	        this.newer = source["newer"];
	        this.available = source["available"];
	        this.callsign = source["callsign"];
	        this.servers = this.convertValues(source["servers"], SavedServer);
	        this.running = source["running"];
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
	
	export class PassportBadge {
	    id: string;
	    icon: string;
	    title: string;
	    desc: string;
	    unit: string;
	    tiers: number[];
	    lower: boolean;
	    value: number;
	    level: number;
	    achieved?: number;
	    flightId?: string;
	
	    static createFrom(source: any = {}) {
	        return new PassportBadge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.icon = source["icon"];
	        this.title = source["title"];
	        this.desc = source["desc"];
	        this.unit = source["unit"];
	        this.tiers = source["tiers"];
	        this.lower = source["lower"];
	        this.value = source["value"];
	        this.level = source["level"];
	        this.achieved = source["achieved"];
	        this.flightId = source["flightId"];
	    }
	}
	export class PassportStamp {
	    iso3: string;
	    iso2: string;
	    name: string;
	    continent: string;
	    first: number;
	    airport: string;
	    flightId?: string;
	    airports: number;
	
	    static createFrom(source: any = {}) {
	        return new PassportStamp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.iso3 = source["iso3"];
	        this.iso2 = source["iso2"];
	        this.name = source["name"];
	        this.continent = source["continent"];
	        this.first = source["first"];
	        this.airport = source["airport"];
	        this.flightId = source["flightId"];
	        this.airports = source["airports"];
	    }
	}
	export class Passport {
	    callsign: string;
	    since: number;
	    updated: number;
	    flights: number;
	    hours: number;
	    stamps: PassportStamp[];
	    continents: string[];
	    badges: PassportBadge[];
	    score: number;
	    maxScore: number;
	
	    static createFrom(source: any = {}) {
	        return new Passport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.callsign = source["callsign"];
	        this.since = source["since"];
	        this.updated = source["updated"];
	        this.flights = source["flights"];
	        this.hours = source["hours"];
	        this.stamps = this.convertValues(source["stamps"], PassportStamp);
	        this.continents = source["continents"];
	        this.badges = this.convertValues(source["badges"], PassportBadge);
	        this.score = source["score"];
	        this.maxScore = source["maxScore"];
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
	
	
	
	export class PlannedRoute {
	    name: string;
	    cruiseFt: number;
	    tasKt: number;
	    waypoints: RouteWaypoint[];
	
	    static createFrom(source: any = {}) {
	        return new PlannedRoute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.cruiseFt = source["cruiseFt"];
	        this.tasKt = source["tasKt"];
	        this.waypoints = this.convertValues(source["waypoints"], RouteWaypoint);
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
	export class PluginPrefs {
	    callsign: string;
	    showLabels: boolean;
	    envSync: boolean;
	    rightSeat: boolean;
	    directP2P: boolean;
	    debugLog: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PluginPrefs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.callsign = source["callsign"];
	        this.showLabels = source["showLabels"];
	        this.envSync = source["envSync"];
	        this.rightSeat = source["rightSeat"];
	        this.directP2P = source["directP2P"];
	        this.debugLog = source["debugLog"];
	    }
	}
	export class PreflightResult {
	    at: number;
	    overall: string;
	    items: CheckItem[];
	
	    static createFrom(source: any = {}) {
	        return new PreflightResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.overall = source["overall"];
	        this.items = this.convertValues(source["items"], CheckItem);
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
	export class ProfileEntry {
	    kind: string;
	    name: string;
	    stream: boolean;
	    output: boolean;
	    category: string;
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.stream = source["stream"];
	        this.output = source["output"];
	        this.category = source["category"];
	        this.warning = source["warning"];
	    }
	}
	export class ProfileData {
	    icao: string;
	    source: string;
	    entries: ProfileEntry[];
	    validated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProfileData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.icao = source["icao"];
	        this.source = source["source"];
	        this.entries = this.convertValues(source["entries"], ProfileEntry);
	        this.validated = source["validated"];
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
	
	export class ProfileInfo {
	    icao: string;
	    hasUser: boolean;
	    hasBundled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProfileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.icao = source["icao"];
	        this.hasUser = source["hasUser"];
	        this.hasBundled = source["hasBundled"];
	    }
	}
	export class QuizQuestion {
	    kind: string;
	    prompt: string;
	    detail: string;
	    diagram: number[][];
	    options: string[];
	    answer: number;
	    explain: string;
	
	    static createFrom(source: any = {}) {
	        return new QuizQuestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.prompt = source["prompt"];
	        this.detail = source["detail"];
	        this.diagram = source["diagram"];
	        this.options = source["options"];
	        this.answer = source["answer"];
	        this.explain = source["explain"];
	    }
	}
	export class Quiz {
	    code: string;
	    questions: QuizQuestion[];
	
	    static createFrom(source: any = {}) {
	        return new Quiz(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.questions = this.convertValues(source["questions"], QuizQuestion);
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
	
	export class QuizResult {
	    code: string;
	    points: number;
	    correct: number;
	    total: number;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new QuizResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.points = source["points"];
	        this.correct = source["correct"];
	        this.total = source["total"];
	        this.at = source["at"];
	    }
	}
	export class QuizStats {
	    rounds: number;
	    best?: QuizResult;
	    recent: QuizResult[];
	    correct: number;
	    asked: number;
	
	    static createFrom(source: any = {}) {
	        return new QuizStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rounds = source["rounds"];
	        this.best = this.convertValues(source["best"], QuizResult);
	        this.recent = this.convertValues(source["recent"], QuizResult);
	        this.correct = source["correct"];
	        this.asked = source["asked"];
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
	export class RunwayWind {
	    airport: string;
	    station: string;
	    runway: string;
	    headKt: number;
	    crossKt: number;
	    gustKt?: number;
	    windText: string;
	
	    static createFrom(source: any = {}) {
	        return new RunwayWind(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.airport = source["airport"];
	        this.station = source["station"];
	        this.runway = source["runway"];
	        this.headKt = source["headKt"];
	        this.crossKt = source["crossKt"];
	        this.gustKt = source["gustKt"];
	        this.windText = source["windText"];
	    }
	}
	export class WxStation {
	    ident: string;
	    name: string;
	    lat: number;
	    lon: number;
	    elevFt: number;
	    metar: string;
	    taf?: string;
	    windDir: number;
	    windKt: number;
	    gustKt?: number;
	    visM: number;
	    ceilingFt?: number;
	    category: string;
	    alongNm: number;
	    offNm: number;
	    tafWarn?: string;
	
	    static createFrom(source: any = {}) {
	        return new WxStation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.elevFt = source["elevFt"];
	        this.metar = source["metar"];
	        this.taf = source["taf"];
	        this.windDir = source["windDir"];
	        this.windKt = source["windKt"];
	        this.gustKt = source["gustKt"];
	        this.visM = source["visM"];
	        this.ceilingFt = source["ceilingFt"];
	        this.category = source["category"];
	        this.alongNm = source["alongNm"];
	        this.offNm = source["offNm"];
	        this.tafWarn = source["tafWarn"];
	    }
	}
	export class RouteBriefing {
	    source: string;
	    fetchedAt: string;
	    stations: WxStation[];
	    legWinds: LegWind[];
	    freezingLevelFt?: number;
	    runwayWinds: RunwayWind[];
	    warnings: string[];
	    totalNm: number;
	    terrain: number[][];
	    terrainSource?: string;
	
	    static createFrom(source: any = {}) {
	        return new RouteBriefing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.fetchedAt = source["fetchedAt"];
	        this.stations = this.convertValues(source["stations"], WxStation);
	        this.legWinds = this.convertValues(source["legWinds"], LegWind);
	        this.freezingLevelFt = source["freezingLevelFt"];
	        this.runwayWinds = this.convertValues(source["runwayWinds"], RunwayWind);
	        this.warnings = source["warnings"];
	        this.totalNm = source["totalNm"];
	        this.terrain = source["terrain"];
	        this.terrainSource = source["terrainSource"];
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
	
	export class RunwayEnd {
	    n: string;
	    la: number;
	    lo: number;
	    d: number;
	
	    static createFrom(source: any = {}) {
	        return new RunwayEnd(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.n = source["n"];
	        this.la = source["la"];
	        this.lo = source["lo"];
	        this.d = source["d"];
	    }
	}
	export class RunwayGeometry {
	    a: string;
	    w: number;
	    e: RunwayEnd[];
	
	    static createFrom(source: any = {}) {
	        return new RunwayGeometry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.a = source["a"];
	        this.w = source["w"];
	        this.e = this.convertValues(source["e"], RunwayEnd);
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
	
	
	export class Sight {
	    id: string;
	    name: string;
	    kind: string;
	    lat: number;
	    lon: number;
	    links: number;
	    alongNm: number;
	    offNm: number;
	    wiki?: string;
	
	    static createFrom(source: any = {}) {
	        return new Sight(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.links = source["links"];
	        this.alongNm = source["alongNm"];
	        this.offNm = source["offNm"];
	        this.wiki = source["wiki"];
	    }
	}
	export class SightCollection {
	    sights: CollectedSight[];
	    kinds: Record<string, number>;
	    pending: string[];
	
	    static createFrom(source: any = {}) {
	        return new SightCollection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sights = this.convertValues(source["sights"], CollectedSight);
	        this.kinds = source["kinds"];
	        this.pending = source["pending"];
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
	export class SimbriefPlan {
	    generated: number;
	    origin: string;
	    destination: string;
	    alternate?: string;
	    callsign?: string;
	    aircraft?: string;
	    route?: string;
	    cruiseFt: number;
	    distanceNm: number;
	    fixes: RouteWaypoint[];
	
	    static createFrom(source: any = {}) {
	        return new SimbriefPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generated = source["generated"];
	        this.origin = source["origin"];
	        this.destination = source["destination"];
	        this.alternate = source["alternate"];
	        this.callsign = source["callsign"];
	        this.aircraft = source["aircraft"];
	        this.route = source["route"];
	        this.cruiseFt = source["cruiseFt"];
	        this.distanceNm = source["distanceNm"];
	        this.fixes = this.convertValues(source["fixes"], RouteWaypoint);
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
	export class SimbriefImport {
	    plan: SimbriefPlan;
	    route: PlannedRoute;
	
	    static createFrom(source: any = {}) {
	        return new SimbriefImport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.plan = this.convertValues(source["plan"], SimbriefPlan);
	        this.route = this.convertValues(source["route"], PlannedRoute);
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
	
	
	export class TaxiRequest {
	    ident: string;
	    fromLat: number;
	    fromLon: number;
	    fromStand: string;
	    toRunway: string;
	    toStand: string;
	
	    static createFrom(source: any = {}) {
	        return new TaxiRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.fromLat = source["fromLat"];
	        this.fromLon = source["fromLon"];
	        this.fromStand = source["fromStand"];
	        this.toRunway = source["toRunway"];
	        this.toStand = source["toStand"];
	    }
	}
	export class TaxiRoute {
	    ident: string;
	    points: number[][];
	    latLon: number[][];
	    stops: number[];
	    stopRunways: string[];
	    names: string[];
	    lengthM: number;
	    target: string;
	
	    static createFrom(source: any = {}) {
	        return new TaxiRoute(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ident = source["ident"];
	        this.points = source["points"];
	        this.latLon = source["latLon"];
	        this.stops = source["stops"];
	        this.stopRunways = source["stopRunways"];
	        this.names = source["names"];
	        this.lengthM = source["lengthM"];
	        this.target = source["target"];
	    }
	}
	export class TerrainProfile {
	    profile: number[][];
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new TerrainProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = source["profile"];
	        this.source = source["source"];
	    }
	}
	export class TourStatus {
	    done: number;
	    next: number;
	    flownNm: number;
	    totalNm: number;
	    flownMin: number;
	    finished: boolean;
	    lastFlight?: number;
	
	    static createFrom(source: any = {}) {
	        return new TourStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.done = source["done"];
	        this.next = source["next"];
	        this.flownNm = source["flownNm"];
	        this.totalNm = source["totalNm"];
	        this.flownMin = source["flownMin"];
	        this.finished = source["finished"];
	        this.lastFlight = source["lastFlight"];
	    }
	}
	export class TourStyle {
	    cruiseFt: number;
	    avoidControlled: boolean;
	    radioNav: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TourStyle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cruiseFt = source["cruiseFt"];
	        this.avoidControlled = source["avoidControlled"];
	        this.radioNav = source["radioNav"];
	    }
	}
	export class TourLeg {
	    from: string;
	    to: string;
	    toName: string;
	    lat: number;
	    lon: number;
	    distanceNm: number;
	    flightMin: number;
	    tags: string[];
	    note: string;
	    manualDone: boolean;
	    title?: string;
	    story?: string;
	    tip?: string;
	    cruiseFt?: number;
	    points?: HistoricPoint[];
	    done: boolean;
	    flightId?: string;
	    doneAt?: number;
	
	    static createFrom(source: any = {}) {
	        return new TourLeg(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.toName = source["toName"];
	        this.lat = source["lat"];
	        this.lon = source["lon"];
	        this.distanceNm = source["distanceNm"];
	        this.flightMin = source["flightMin"];
	        this.tags = source["tags"];
	        this.note = source["note"];
	        this.manualDone = source["manualDone"];
	        this.title = source["title"];
	        this.story = source["story"];
	        this.tip = source["tip"];
	        this.cruiseFt = source["cruiseFt"];
	        this.points = this.convertValues(source["points"], HistoricPoint);
	        this.done = source["done"];
	        this.flightId = source["flightId"];
	        this.doneAt = source["doneAt"];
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
	export class Tour {
	    id: string;
	    name: string;
	    created: number;
	    from: string;
	    fromName: string;
	    fromLat: number;
	    fromLon: number;
	    mode: string;
	    hoursPerLeg: number;
	    tasKt: number;
	    minRunwayM: number;
	    direction: number;
	    to?: string;
	    legs: TourLeg[];
	    style: TourStyle;
	    notes?: string[];
	    historic?: string;
	    intro?: string;
	    era?: string;
	    aircraft?: string;
	    progress?: TourStatus;
	
	    static createFrom(source: any = {}) {
	        return new Tour(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.created = source["created"];
	        this.from = source["from"];
	        this.fromName = source["fromName"];
	        this.fromLat = source["fromLat"];
	        this.fromLon = source["fromLon"];
	        this.mode = source["mode"];
	        this.hoursPerLeg = source["hoursPerLeg"];
	        this.tasKt = source["tasKt"];
	        this.minRunwayM = source["minRunwayM"];
	        this.direction = source["direction"];
	        this.to = source["to"];
	        this.legs = this.convertValues(source["legs"], TourLeg);
	        this.style = this.convertValues(source["style"], TourStyle);
	        this.notes = source["notes"];
	        this.historic = source["historic"];
	        this.intro = source["intro"];
	        this.era = source["era"];
	        this.aircraft = source["aircraft"];
	        this.progress = this.convertValues(source["progress"], TourStatus);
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
	
	export class TourRequest {
	    name: string;
	    from: string;
	    legs: number;
	    hoursPerLeg: number;
	    tasKt: number;
	    minRunwayM: number;
	    mode: string;
	    to?: string;
	    direction: number;
	    seed: number;
	    keep?: TourLeg[];
	    style: TourStyle;
	
	    static createFrom(source: any = {}) {
	        return new TourRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.from = source["from"];
	        this.legs = source["legs"];
	        this.hoursPerLeg = source["hoursPerLeg"];
	        this.tasKt = source["tasKt"];
	        this.minRunwayM = source["minRunwayM"];
	        this.mode = source["mode"];
	        this.to = source["to"];
	        this.direction = source["direction"];
	        this.seed = source["seed"];
	        this.keep = this.convertValues(source["keep"], TourLeg);
	        this.style = this.convertValues(source["style"], TourStyle);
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
	
	
	export class UpdateInfo {
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	    }
	}
	
	
	export class YearAircraft {
	    icao: string;
	    flights: number;
	    hours: number;
	
	    static createFrom(source: any = {}) {
	        return new YearAircraft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.icao = source["icao"];
	        this.flights = source["flights"];
	        this.hours = source["hours"];
	    }
	}
	export class YearBuddy {
	    callsign: string;
	    flights: number;
	    hours: number;
	
	    static createFrom(source: any = {}) {
	        return new YearBuddy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.callsign = source["callsign"];
	        this.flights = source["flights"];
	        this.hours = source["hours"];
	    }
	}
	export class YearRecord {
	    value: number;
	    route: string;
	    date: number;
	    flightId: string;
	
	    static createFrom(source: any = {}) {
	        return new YearRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.route = source["route"];
	        this.date = source["date"];
	        this.flightId = source["flightId"];
	    }
	}
	export class YearReview {
	    year: number;
	    years: number[];
	    flights: number;
	    hours: number;
	    distanceNm: number;
	    landings: number;
	    nightLandings: number;
	    butters: number;
	    airports: number;
	    newAirports: number;
	    favAirport: string;
	    favVisits: number;
	    countries: PassportStamp[];
	    newCountries: number;
	    monthHours: number[];
	    busiestMonth: number;
	    aircraft: YearAircraft[];
	    buddies: YearBuddy[];
	    togetherHours: number;
	    longest?: YearRecord;
	    highest?: YearRecord;
	    bestLanding?: YearRecord;
	    first: number;
	    last: number;
	    tracks: number[][][];
	    badgesUp: number;
	
	    static createFrom(source: any = {}) {
	        return new YearReview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.years = source["years"];
	        this.flights = source["flights"];
	        this.hours = source["hours"];
	        this.distanceNm = source["distanceNm"];
	        this.landings = source["landings"];
	        this.nightLandings = source["nightLandings"];
	        this.butters = source["butters"];
	        this.airports = source["airports"];
	        this.newAirports = source["newAirports"];
	        this.favAirport = source["favAirport"];
	        this.favVisits = source["favVisits"];
	        this.countries = this.convertValues(source["countries"], PassportStamp);
	        this.newCountries = source["newCountries"];
	        this.monthHours = source["monthHours"];
	        this.busiestMonth = source["busiestMonth"];
	        this.aircraft = this.convertValues(source["aircraft"], YearAircraft);
	        this.buddies = this.convertValues(source["buddies"], YearBuddy);
	        this.togetherHours = source["togetherHours"];
	        this.longest = this.convertValues(source["longest"], YearRecord);
	        this.highest = this.convertValues(source["highest"], YearRecord);
	        this.bestLanding = this.convertValues(source["bestLanding"], YearRecord);
	        this.first = source["first"];
	        this.last = source["last"];
	        this.tracks = source["tracks"];
	        this.badgesUp = source["badgesUp"];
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

