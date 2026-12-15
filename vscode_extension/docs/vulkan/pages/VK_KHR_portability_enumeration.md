[**VK_KHR_portability_enumeration**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_portability_enumeration.html) — instance extension

## Description

This extension allows applications to control whether non-conformant Vulkan devices are included in the results of physical device enumeration. This prevents applications from accidentally using non-conformant devices, which may lack expected functionality or otherwise diverge from the requirements of the Vulkan Specification.

The mechanism for identifying an implementation as non-conformant is specific to each platforms Vulkan loader implementation. Refer to platform-specific documentation for further details.

This extension is implemented in the loader.

## New Enum Constants

- `VK_KHR_PORTABILITY_ENUMERATION_EXTENSION_NAME`
- `VK_KHR_PORTABILITY_ENUMERATION_SPEC_VERSION`
- Extending [VkInstanceCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html):

  - [VK\_INSTANCE\_CREATE\_ENUMERATE\_PORTABILITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html)
