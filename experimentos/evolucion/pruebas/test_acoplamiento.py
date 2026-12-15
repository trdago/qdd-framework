"""capas/acoplamiento.py: si la tienda se entrega entera a la factura o solo una función para guardarse."""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "capas"))
import acoplamiento  # noqa: E402

ENTERA = """class Tienda:
    def _conectar(self, factura):
        factura._tienda = self
        setattr(factura, "_otra", self)
        self.ultima = self
"""
FUNCION = """class Tienda:
    def _conectar(self, factura):
        factura._al_guardar = self._guardar_factura
        factura.ligar(self.guardar)
"""


def test_la_tienda_entera_se_cuenta_y_una_funcion_no():
    assert acoplamiento.entrega_la_tienda(ENTERA) == [3, 4], "self.ultima = self no la entrega a otro"
    assert acoplamiento.entrega_la_tienda(FUNCION) == []


# contrato: experimentos#0e4462b8
def test_medir_cuenta_por_condicion_y_dice_la_vez(tmp_path, capsys):
    for condicion, vez, fuente in [("sin-capas", 0, ENTERA), ("sin-capas", 1, FUNCION), ("con-capas", 0, FUNCION)]:
        adaptador = tmp_path / condicion / f"vez-{vez:02d}" / "b_qdd" / "proyecto" / "cobros" / "tienda.py"
        adaptador.parent.mkdir(parents=True)
        adaptador.write_text(fuente)
    salida = tmp_path / "a.json"
    acoplamiento.main(["--raiz", str(tmp_path), "--salida", str(salida)])
    informe = json.loads(salida.read_text())
    assert informe["sin-capas"]["entrega_la_tienda"] == 1 and informe["sin-capas"]["veces"] == 2
    assert [f["vez"] for f in informe["sin-capas"]["filas"] if f["entrega_la_tienda"]] == [0]
    assert informe["con-capas"]["entrega_la_tienda"] == 0
    assert str(Path.home()) not in salida.read_text()
