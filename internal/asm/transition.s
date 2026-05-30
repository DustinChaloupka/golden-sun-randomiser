@ =====================================================================
@ Golden Sun Save-and-Switch Transition Hook
@ Packages party, stats, Djinn, inventories, and triggers BIOS reset
@
@ This routine intercepts the game when a portal transition occurs. It copies:
@ 1. Active party parameters (formation order, size) from WRAM
@ 2. Character stats, level, Djinn, and inventories from the PC Data array in WRAM
@
@ These are written to a consolidated transfer block in SRAM or WRAM. Finally,
@ it sets the bootloader flag, clears the BIOS reset vector at 0x03007ffa, and
@ issues a BIOS soft reset (SWI 0x0) to reload the system and invoke the bootloader.
@ =====================================================================

.arm
.text
.global _start

@ ---------------------------------------------------------------------
@ Layout-Agnostic Parameters (To be overridden/defined during compilation)
@ ---------------------------------------------------------------------
.equ SRC_PARTY_ADDR,             0x02000458   @ WRAM source address of party order/formation
.equ PARTY_DATA_SIZE,            0x0000000C   @ Size of party order/parameters (in bytes)

.equ SRC_CHAR_DATA_ADDR,         0x02000520   @ WRAM source address of PC Data array
.equ CHAR_DATA_SIZE,             0x00000A60   @ Total size of PC Data array (8 * 332 = 2656 bytes)

.equ DEST_TRANSFER_BLOCK_ADDR,   0x0E00F004   @ SRAM/WRAM destination address for transfer block
.equ BOOT_FLAG_ADDR,             0x0E00F000   @ SRAM/WRAM address of persistence boot flag
.equ BOOT_FLAG_VAL,              0x55         @ Magic value indicating "Boot Relocated ROM"

_start:
    @ Step 1: Copy Party Formation/Order data to transfer block
    ldr r0, =DEST_TRANSFER_BLOCK_ADDR
    ldr r1, =SRC_PARTY_ADDR
    ldr r2, =PARTY_DATA_SIZE
    bl copy_memory

    @ Step 2: Copy Character WRAM block (levels, stats, Djinn, inventories)
    ldr r0, =(DEST_TRANSFER_BLOCK_ADDR + PARTY_DATA_SIZE)
    ldr r1, =SRC_CHAR_DATA_ADDR
    ldr r2, =CHAR_DATA_SIZE
    bl copy_memory

    @ Step 3: Set bootloader flag to request secondary/relocated ROM boot
    ldr r0, =BOOT_FLAG_ADDR
    mov r1, #BOOT_FLAG_VAL
    strb r1, [r0]

    @ Step 4: Clear GBA BIOS reset flag at 0x03007ffa to ensure normal ROM boot
    ldr r0, =0x03007ffa
    mov r1, #0
    strh r1, [r0]

    @ Step 5: Trigger BIOS Soft Reset (SWI 0x0)
    swi 0x0

@ ---------------------------------------------------------------------
@ Byte-by-byte memory copy helper
@ Input: r0 = Destination, r1 = Source, r2 = Size (in bytes)
@ Clobbers: r0, r1, r2, r3
@ ---------------------------------------------------------------------
copy_memory:
    cmp r2, #0
    beq copy_done
copy_loop:
    ldrb r3, [r1], #1
    strb r3, [r0], #1
    subs r2, r2, #1
    bne copy_loop
copy_done:
    bx lr

.pool
