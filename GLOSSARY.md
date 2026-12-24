# ohm

A command-line helper for identifying and choosing resistors.

## Language

**Marking**:
What is printed on a resistor to state its value: either color bands or an SMD code.

**Color code**:
What each color states at each position among a resistor's color bands.
_Avoid_: Axial code, band code

**Decode**:
Turn a **Marking** into the **Readings** it states.
_Avoid_: Calculate

**Reading**:
What a **Marking** states when taken from one end: a value, plus any tolerance and temperature coefficient. Color bands can have two; an SMD code has one.
_Avoid_: Interpretation, result

**Reversed**:
Said of a **Reading** taken from the end opposite to the one typed, whether or not the typed order also gives a Reading.
_Avoid_: Flipped, backwards

**Encode**:
Turn a value into the **Marking** that states it.
_Avoid_: Reverse lookup

**Standard value**:
A value that belongs to an E-series, and so can be bought as a real part.
_Avoid_: Preferred value, nominal value
