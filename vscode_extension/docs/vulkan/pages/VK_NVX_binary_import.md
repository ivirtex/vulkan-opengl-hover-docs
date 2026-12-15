[**VK_NVX_binary_import**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_binary_import.html) — device extension

## Description

This extension allows applications to import CuBIN binaries and execute them.

> There is currently no specification language written for this extension. The links to APIs defined by the extension are to stubs that only include generated content such as API declarations and implicit valid usage statements.

## New Object Types

- [VkCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionNVX.html)
- [VkCuModuleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleNVX.html)

## New Commands

- [vkCmdCuLaunchKernelNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCuLaunchKernelNVX.html)
- [vkCreateCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCuFunctionNVX.html)
- [vkCreateCuModuleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCuModuleNVX.html)
- [vkDestroyCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCuFunctionNVX.html)
- [vkDestroyCuModuleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCuModuleNVX.html)

## New Structures

- [VkCuFunctionCreateInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionCreateInfoNVX.html)
- [VkCuLaunchInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuLaunchInfoNVX.html)
- [VkCuModuleCreateInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleCreateInfoNVX.html)
- Extending [VkCuModuleCreateInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleCreateInfoNVX.html):

  - [VkCuModuleTexturingModeCreateInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleTexturingModeCreateInfoNVX.html)

## New Enum Constants

- `VK_NVX_BINARY_IMPORT_EXTENSION_NAME`
- `VK_NVX_BINARY_IMPORT_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_CU\_FUNCTION\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
  - [VK\_OBJECT\_TYPE\_CU\_MODULE\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CU\_FUNCTION\_CREATE\_INFO\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CU\_LAUNCH\_INFO\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CU\_MODULE\_CREATE\_INFO\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CU\_MODULE\_TEXTURING\_MODE\_CREATE\_INFO\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html) is supported:

- Extending [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html):

  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_CU\_FUNCTION\_NVX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_CU\_MODULE\_NVX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
