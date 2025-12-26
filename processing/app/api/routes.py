
from fastapi import APIRouter
from app.schemas.payment import PaymentIn
from app.services.queue import enqueue
from app.services.audit import write_audit

router = APIRouter(prefix="/internal")

@router.post("/payment")
def process_payment(payload: PaymentIn):
    write_audit("RECEIVED", payload.dict())
    enqueue(payload.dict())
    return {"status": "queued"}
