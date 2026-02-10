# Split-Flap-Display Simulator

This is a Tool that simulates a Split Flap Display(SFD).
It takes an input (text) and turns it into the output displayed on the SFD.


## Parts 

It has to simulate the following parts

- Characters (Two Flaps combined to display a character)
- Flap(s) (either top or bottom part of a character)
- Module (Many Flaps inside this module)
    - Current Positioning of the Module (what flap is showing)

## How?

It will know the current state of the board which is made up of the current state of each of the modules
It then knows also the end state of the board, which is the desired state. 
With these two states it can calculate how often each Module needs to turn (flip to the next flap).

Input (Text) => Converted into Desired Board State 
Current Board State - Desired Board State => Movement State for the Board (which Module to move how often)


### The Flap

Each Flap is made up of two sides:
- Front 
- Back

Current State => Front is shown (on the Top)
After a 'move' => Back is shown (on the bottom)

Therefore the 'back' will always be on the bottom and the 'front' always on top

A -> B 

Top half 'A' => Bottom Half 'B'
Bottom half 'A' => Disapears

          `[b(t)]` (new, comes in from next flap)
`[a(t)]` =>  `[b(b)]`
`[a(b)]` => removed to back

Front Back

## Question

Do I need to keep track of the individual Flaps (Front/Back) or is keeping track of Characters enough?
