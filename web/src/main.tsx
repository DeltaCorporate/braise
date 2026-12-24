import { render } from "preact";
import { NAME } from "./brand";

render(<p>{NAME}</p>, document.getElementById("app")!);
