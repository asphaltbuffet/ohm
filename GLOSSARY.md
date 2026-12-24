# ohm

A command-line helper for identifying and choosing resistors.

## Language

**Marking**:
What is printed on a resistor to state its value: either color bands or an SMD code.

**Decode**:
Turn a **Marking** into the value it states.
_Avoid_: Calculate

**Encode**:
Turn a value into the **Marking** that states it.
_Avoid_: Reverse lookup

**Standard value**:
A value that belongs to an E-series, and so can be bought as a real part.
_Avoid_: Preferred value, nominal value
