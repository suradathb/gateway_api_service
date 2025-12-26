
from pydantic import BaseModel
from decimal import Decimal

class PaymentIn(BaseModel):
    amount: Decimal
    currency: str
    customer_id: str
    reference_no: str
