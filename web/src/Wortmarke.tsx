// SPDX-License-Identifier: AGPL-3.0-only

// Wortmarke: Bildzeichen „Wachendes Auge“ und der Name (Open fett, Wacht normal).
import { MarkenName, MarkenZeichen } from "./MarkeAnzeige";
import { Zeichen } from "./Zeichen";

export function Wortmarke({ klein = false }: { klein?: boolean }) {
  return (
    <div className={klein ? "wortmarke wortmarke-klein" : "wortmarke"}>
      <MarkenZeichen gross={!klein} sonst={<Zeichen klein={klein} className="zeichen" />} />
      <MarkenName />
    </div>
  );
}
