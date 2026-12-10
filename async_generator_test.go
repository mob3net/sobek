package sobek

import "testing"

func TestAsyncGeneratorBasic(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		yield 1;
		yield 2;
		return 3;
	}
	var g = gen();
	var out = [];
	var r1 = await g.next();
	out.push(r1.value + ":" + r1.done);
	var r2 = await g.next();
	out.push(r2.value + ":" + r2.done);
	var r3 = await g.next();
	out.push(r3.value + ":" + r3.done);
	var r4 = await g.next();
	out.push(r4.value + ":" + r4.done);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("1:false,2:false,3:true,undefined:true"), t)
}

func TestAsyncGeneratorForAwait(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; yield 3; }
	var out = [];
	for await (const v of gen()) { out.push(v); }
	return out.join("");
	`
	testAsyncFunc(SCRIPT, asciiString("123"), t)
}

func TestAsyncGeneratorForAwaitInterleaving(t *testing.T) {
	const SCRIPT = `
	const actual = [];
	const iterations = 2;
	async function* naturalNumbers(start) {
		let current = start;
		while (current > 0) yield Promise.resolve(current--);
	}
	async function trigger() {
		for await (const num of naturalNumbers(iterations)) actual.push("Await: " + num);
	}
	function countdown(counter) {
		actual.push("Promise: " + counter);
		if (counter > 0) return Promise.resolve(counter - 1).then(countdown);
		return Promise.resolve();
	}
	const done = trigger();
	await countdown(iterations * 2);
	await done;
	return actual.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("Promise: 4,Promise: 3,Await: 2,Promise: 2,Promise: 1,Await: 1,Promise: 0"), t)
}

func TestAsyncGeneratorAwaitInside(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		var x = await Promise.resolve(5);
		yield x + 1;
	}
	var r = await gen().next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(6), t)
}

func TestAsyncGeneratorAwaitsYieldOperand(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield Promise.resolve(7); }
	var r = await gen().next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(7), t)
}

func TestAsyncGeneratorQueuedNext(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; }
	var it = gen();
	var p1 = it.next();
	var p2 = it.next();
	var a = await p1;
	var b = await p2;
	return a.value + ":" + b.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2"), t)
}

func TestAsyncGeneratorReturn(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; yield 2; }
	var it = gen();
	var r1 = await it.next();
	var r2 = await it.return(9);
	var r3 = await it.next();
	return r1.value + ":" + r2.value + ":" + r2.done + ":" + r3.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:9:true:true"), t)
}

func TestAsyncGeneratorThrow(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		try {
			yield 1;
		} catch (e) {
			yield "caught:" + e;
		}
	}
	var it = gen();
	var r1 = await it.next();
	var r2 = await it.throw("x");
	return r1.value + ":" + r2.value + ":" + r2.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:caught:x:false"), t)
}

func TestAsyncGeneratorSymbolAsyncIterator(t *testing.T) {
	const SCRIPT = `
	async function* gen() { yield 1; }
	var g = gen();
	return typeof g[Symbol.asyncIterator];
	`
	testAsyncFunc(SCRIPT, asciiString("function"), t)
}

func TestAsyncGeneratorFunctionConstructor(t *testing.T) {
	const SCRIPT = `
	var AGF = Object.getPrototypeOf(async function*() {}).constructor;
	var f = new AGF("a", "yield a;");
	var r = await f(4).next();
	return r.value;
	`
	testAsyncFunc(SCRIPT, valueInt(4), t)
}

func TestAsyncGeneratorMethodForms(t *testing.T) {
	const SCRIPT = `
	var obj = { async *m() { yield 1; } };
	class C { async *m() { yield 2; } }
	var a = await obj.m().next();
	var b = await new C().m().next();
	return a.value + ":" + b.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2"), t)
}

func TestAsyncGeneratorFinallyReturn(t *testing.T) {
	const SCRIPT = `
	var log = [];
	async function* gen() {
		try { yield 1; } finally { log.push("fin"); }
	}
	var it = gen();
	await it.next();
	var r = await it.return(9);
	return r.value + ":" + r.done + ":" + log.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("9:true:fin"), t)
}

func TestAsyncGeneratorBodyThrows(t *testing.T) {
	const SCRIPT = `
	async function* gen() { throw new Error("boom"); }
	try {
		await gen().next();
		return "no";
	} catch (e) {
		return e.message;
	}
	`
	testAsyncFunc(SCRIPT, asciiString("boom"), t)
}

func TestAsyncGeneratorRejectedYieldOperand(t *testing.T) {
	const SCRIPT = `
	async function* gen() {
		try {
			yield Promise.reject(new Error("bad"));
		} catch (e) {
			yield "caught:" + e.message;
		}
	}
	var r = await gen().next();
	return r.value + ":" + r.done;
	`
	testAsyncFunc(SCRIPT, asciiString("caught:bad:false"), t)
}

func TestAsyncGeneratorAfterCompletion(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	var it = gen();
	var a = await it.next();
	var b = await it.next();
	var c = await it.return(5);
	return a.done + ":" + b.done + ":" + c.done + ":" + c.value;
	`
	testAsyncFunc(SCRIPT, asciiString("true:true:true:5"), t)
}

func TestAsyncGeneratorNotConstructor(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	try {
		new gen();
		return "constructed";
	} catch (e) {
		return e instanceof TypeError ? "typeerror" : "other";
	}
	`
	testAsyncFunc(SCRIPT, asciiString("typeerror"), t)
}

func TestAsyncGeneratorToStringTag(t *testing.T) {
	const SCRIPT = `
	async function* gen() {}
	return Object.prototype.toString.call(gen());
	`
	testAsyncFunc(SCRIPT, asciiString("[object AsyncGenerator]"), t)
}

func TestAsyncGeneratorYieldStarAsync(t *testing.T) {
	const SCRIPT = `
	async function* inner() { yield 1; yield 2; return 3; }
	async function* outer() {
		var r = yield* inner();
		yield "r:" + r;
	}
	var it = outer();
	var a = await it.next();
	var b = await it.next();
	var c = await it.next();
	var d = await it.next();
	return a.value + ":" + b.value + ":" + c.value + ":" + d.done;
	`
	testAsyncFunc(SCRIPT, asciiString("1:2:r:3:true"), t)
}

func TestAsyncGeneratorYieldStarSync(t *testing.T) {
	const SCRIPT = `
	async function* g() { yield* [4, 5]; }
	var out = [];
	for await (const v of g()) out.push(v);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("4,5"), t)
}

func TestAsyncGeneratorYieldStarThrow(t *testing.T) {
	const SCRIPT = `
	async function* inner() {
		try { yield 1; } catch (e) { yield "inner:" + e; }
	}
	async function* outer() { yield* inner(); yield "end"; }
	var it = outer();
	var a = await it.next();
	var b = await it.throw("x");
	var c = await it.next();
	return a.value + ":" + b.value + ":" + c.value;
	`
	testAsyncFunc(SCRIPT, asciiString("1:inner:x:end"), t)
}

func TestAsyncGeneratorYieldStarAwaitValues(t *testing.T) {
	const SCRIPT = `
	function* values() {
		yield Promise.resolve(10);
		yield Promise.resolve(20);
	}
	async function* g() { yield* values(); }
	var out = [];
	for await (const v of g()) out.push(v);
	return out.join(",");
	`
	testAsyncFunc(SCRIPT, asciiString("10,20"), t)
}
