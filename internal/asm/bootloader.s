@ =====================================================================
@ Golden Sun Dual-ROM Bootloader Hook
@ Intercepts boot process at 0x080000C0
@
@ This bootloader intercepts the Game Boy Advance boot sequence to decide
@ whether to execute the primary ROM or a secondary relocated ROM mapped
@ at 0x09000000. It reads a persistence flag stored in memory (WRAM or SRAM).
@ If the flag matches BOOT_FLAG_VAL, the flag is cleared and execution jumps
@ to the relocated ROM entry point. Otherwise, execution continues to the
@ original/relocated entry point of the primary ROM.
@ =====================================================================

.arm
.text
.global _start

@ ---------------------------------------------------------------------
@ Layout-Agnostic Parameters (To be overridden/defined during compilation)
@ ---------------------------------------------------------------------
.equ BOOT_FLAG_ADDR, 0x02000000   @ Address of persistent boot flag (WRAM or SRAM)
.equ BOOT_FLAG_VAL,  0x55         @ Magic value indicating "Boot Relocated ROM"
.equ RELOC_ENTRY,    0x090000C0   @ Relocated secondary ROM entry point
.equ ORIG_ENTRY,     0x08000100   @ Original entry point of primary ROM (relocated)

_start:
    @ Load the persistence boot flag address
    ldr r0, =BOOT_FLAG_ADDR
    
    @ Read the boot flag byte
    ldrb r1, [r0]
    
    @ Check if it matches the relocated boot magic value
    cmp r1, #BOOT_FLAG_VAL
    beq .boot_relocated

.boot_primary:
    @ Flag is not set or invalid. Clear it just in case and jump to primary ROM
    mov r1, #0
    strb r1, [r0]
    ldr pc, =ORIG_ENTRY

.boot_relocated:
    @ Flag matches magic value. Clear the flag to prevent reboot loops
    mov r1, #0
    strb r1, [r0]
    
    @ Jump directly to the relocated ROM entry point
    ldr pc, =RELOC_ENTRY

.pool
