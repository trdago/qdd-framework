"""Lo único que se guarda de una tarjeta: su marca y sus últimos 4 dígitos."""


def solo_digitos(numero):
    digitos = "".join(c for c in str(numero) if c.isdigit())
    if len(digitos) < 12 or len(digitos) > 19:
        raise ValueError("número de tarjeta inválido")
    return digitos


def marca_de(numero):
    digitos = solo_digitos(numero)
    if digitos.startswith("4"):
        return "visa"
    if digitos[:2] in {"51", "52", "53", "54", "55"}:
        return "mastercard"
    if digitos[:2] in {"34", "37"}:
        return "amex"
    return "otra"


def final_de(numero):
    return solo_digitos(numero)[-4:]
