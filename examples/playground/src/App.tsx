import { useEffect, useRef, useState, } from "react";
import "./App.css";
import { importPKCS8, SignJWT } from "jose";

const url = "localhost:8080";

async function callBackend<T = any>(params: {
  endpoint: string;
  method?: string;
  body?: Record<string, any>;
}) {
  const res = await fetch(`http://${url}/${params.endpoint}`, {
    headers: {
      "Content-Type": "application/json",
      "Access-Control-Allow-Credentials": "true",
    },
    method: params.method || "POST",
    body: params.body ? JSON.stringify(params.body) : undefined,
    credentials: "include",
  });
  const body = await res.json();

  if (!res.ok) {
    return {
      success: false,
      error: body.error,
    } as const
  }

  return body as T
}

async function connectBackend(params: { onMessage(payload: Record<string, any>): void }) {
  const conn = new WebSocket("ws://" + url + "/ws");

  conn.onmessage = function (evt) {
    const payload = JSON.parse(evt.data) as Record<string, any>;
    params.onMessage(payload);
  };

  return conn;
}

const algorithm = "Ed25519";

// const keyId = "2be29838-79ea-493c-bf2f-882fb1ccf731";

async function register(username: string, keyId: string, privateKey: string) {
 const pkcs8 =
  "-----BEGIN PRIVATE KEY-----\n" +
  privateKey +
  "\n-----END PRIVATE KEY-----";
  
  const ecPrivateKey = await importPKCS8(pkcs8, algorithm);

  const signedJWT = await new SignJWT({ username: username, role: "user" })
    .setProtectedHeader({
      alg: "EdDSA",
    })
    .sign(ecPrivateKey);

  console.log(signedJWT);

  const { id } = await callBackend({
    endpoint: "users",
    method: "POST",
    body: {
      token: signedJWT,
      keyId,
    },
  });

  const signInJWT = await new SignJWT({ sub: id, username, role: "user" })
    .setProtectedHeader({
      alg: "EdDSA",
      kid: keyId,
    })
    .sign(ecPrivateKey);
  console.log(signInJWT);

  await callBackend({
    endpoint: "auth/sign-in",
    method: "POST",
    body: {
      token: signInJWT,
      keyId,
    },
  });

  return { id };
}

const Pages = {
  login: LoginPage,
  list: ListPage,
  room: RoomPage,
};

type Navigate = (arg: { to: keyof typeof Pages | `${keyof typeof Pages}/${string}` }) => void;

function App() {
  const [page, setPage] = useState("login");

  const Page = Object.entries(Pages).find((x) => page.startsWith(x[0]));

  const Comp = Page![1];

  return (
    <Comp
      nav={(a) => {
        setPage(a.to);
      }}
      path={page}
    />
  );

}

function useAsyncState<T = void>(prop?: { inintialData?: T }) {
  const [data, setData] = useState<T | undefined>(prop?.inintialData);
  const [state, setState] = useState<"idle" | "pending" | "error">("idle");

  async function updateData(fn: () => Promise<T>) {
    setState("pending");
    try {
      const res = await fn();
      setData(res);
      setState("idle");
      return res;
    } catch {
      setData(undefined);
      setState("error");
    }
  }

  return {
    state,
    data,
    updateData,
  };
}

function RoomPage(props: { path: string; nav: Navigate }) {
  const roomID = props.path.split("/")[1];

  return <div>{roomID}</div>;
}

interface Message {
  author: string,
  data: {
    content: string;
    kind: number;
  }
}

function ListPage() {
  const { data, state, updateData } = useAsyncState<{
    list: { id: string; members: { id: string }[]; name: string }[];
  }>();
  const conn = useRef<WebSocket>(null);
  const [messages, setMessages] = useState(new Map<string, Message[]>());
  const [roomId, setRoomId] = useState<string | undefined>(undefined);

  useEffect(() => {
    if (conn.current) return;
    connectBackend({
      onMessage(payload) {
        const newMsg = payload as Message
        console.log({ NewMessage: newMsg });

        setMessages((prev) => {
          const prevMsg = new Map(prev.entries());
          const msg = prevMsg.get(payload.roomId) || [];
          prevMsg.set(payload.roomId, [...msg, newMsg]);
          return prevMsg;
        });
      },
    })
      .then((c) => {
        conn.current = c;
        console.log("WS ready");
      })
      .catch(console.log);

    return () => {
      if (conn.current !== null) {
        conn.current = null;
      }
    };
  }, []);

  useEffect(() => {
    if (roomId === undefined) return;
    callBackend({
      endpoint: `rooms/${roomId}/join`,
      method: "POST",
    }).then(() => {
      console.log("connected to " + roomId);
    });
    return () => {
      callBackend({
        endpoint: `rooms/${roomId}/leave`,
        method: "POST",
      }).then(() => {
        console.log("disconnected to " + roomId);
      });
    };
  }, [roomId]);

  useEffect(() => {
    updateData(() => {
      const res = callBackend({
        endpoint: "rooms",
        method: "GET",
      });

      return res;
    });
  }, [roomId]);

  async function update() {
    const res = await callBackend({
      endpoint: `rooms/${roomId}`,
      method: "PUT",
      body: {
        // members:["89asvasasv"]
      },
    });
    console.log(res);
  }

  if (state === "pending") {
    return <div>Loading...</div>;
  } else if (state === "error" || data === undefined) {
    return <div>err</div>;
  }

  if (roomId === undefined) {
    return (
      <div className="card">
        <ul>
          <button
            onClick={() => {
              updateData(() => {
                const res = callBackend({
                  endpoint: "rooms",
                  method: "GET",
                });

                return res;
              });
            }}
          >
            Reload
          </button>
          {data.list.map((x) => {
            return <li onClick={() => setRoomId(x.id)}>{x.name}</li>;
          })}
        </ul>
      </div>
    );
  }

  const roomMessages = messages.has(roomId) ? messages.get(roomId)! : [];
  return (
    <div>
      <button onClick={update}>Update</button>
      <button
        onClick={() => {
          setRoomId(undefined);
        }}
      >
        Back
      </button>
      {roomId}
      <ul>
        {roomMessages.map((msg) => {
          return (
            <li>
              {msg.author} | {msg.data.content} {msg.data.kind}
            </li>
          );
        })}
      </ul>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const data = new FormData(e.currentTarget);
          const msg = data.get("message")?.toString() || "";
          // if (!msg) return
          conn.current?.send(
            JSON.stringify({
              type: "text-message",
              data: {
                content: msg,
                kind: 0,
              },
              roomId: roomId,
            }),
          );
        }}
      >
        <input name="message" />
        <button>Send</button>
      </form>
    </div>
  );
}

function LoginPage(props: { nav: Navigate }) {
  return (
    <div className="card">
      <form
      className="stack"
        onSubmit={async (e) => {
          e.preventDefault();
          const data = new FormData(e.target);
          const username = data.get("username")?.toString() || "";
          const keyId = data.get("keyId")?.toString() || "";
          const privateKey = data.get("privateKey")?.toString() || "";
          await register(username, keyId, privateKey);
          const userRes = await callBackend<{ success: true, list: { id: string }[] }>({
            endpoint: "users",
            method: "GET",
          });

          if (userRes.success === false) {
            return
          }

          const contractRes = await callBackend({
            endpoint: "contracts",
            method: "POST",
            body: {
              forType: "text-message",
              schema: JSON.stringify({
                type: "object",
                required: ["content", "kind"],
                properties: {
                  content: { type: "string", minLength: 1 },
                  kind: { type: "integer", minimum: 0, maximum: 1 },
                },
                additionalProperties: false,
              }),
            },
          });
          await callBackend({
            endpoint: "rooms",
            method: "POST",
            body: {
              name: "Welcome",
              members: userRes.list.map((x) => x.id),
              contracts: [contractRes.id],
            },
          });
          props.nav({ to: "list" });
        }}
      >
        <input name="username" placeholder="username" />
        <input name="keyId" placeholder="Key id" />
        <input name="privateKey" placeholder="Private key" />
        <button>Connect</button>
      </form>
    </div>
  );
}

export default App;
