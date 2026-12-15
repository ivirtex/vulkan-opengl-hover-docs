[**VkFlags64**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html) — Vulkan 64-bit bitmasks

A collection of 64-bit flags is represented by a bitmask using the type [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html):

```c
// Provided by VK_VERSION_1_3, VK_KHR_synchronization2
typedef uint64_t VkFlags64;
```

## Description

When the 31 bits available in [VkFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags.html) are insufficient, the [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html) type can be passed to commands and structures to represent up to 64 options. [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html) is not used directly in the API. Instead, a `Vk*Flags2` type which is an alias of [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html), and whose name matches the corresponding `Vk*FlagBits2` that are valid for that type, is used.

Any `Vk*Flags2` member or parameter used in the API as an input **must** be a valid combination of bit flags. A valid combination is either zero or the bitwise OR of valid bit flags.

An individual bit flag is valid for a `Vk*Flags2` type if it would be a [valid enumerant](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-validusage-enums) when used with the equivalent `Vk*FlagBits2` type, where the bits type is obtained by taking the flag type and replacing the trailing `Flags2` with `FlagBits2`. For example, a flag value of type [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html) **must** contain only bit flags defined by [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html).

Any `Vk*Flags2` member or parameter returned from a query command or otherwise output from Vulkan to the application **may** contain bit flags undefined in its corresponding `Vk*FlagBits2` type. An application **cannot** rely on the state of these unspecified bits.

> Both the `Vk*FlagBits2` type, and the individual bits defined for that type, are defined as `uint64_t` integers in the C API. This is in contrast to the 32-bit types, where the `Vk*FlagBits` type is defined as a C `enum` and the individual bits as enumerants belonging to that `enum`. As a result, there is less compile time type checking possible for the 64-bit types. This is unavoidable since there is no sufficiently portable way to define a 64-bit `enum` type in C99.
