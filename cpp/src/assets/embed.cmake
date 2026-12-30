# Writes OUTPUT with every file of DIR and DIR/icons, included through the assembler.
function(pabochan_embed_static DIR OUTPUT)
    file(GLOB files RELATIVE ${DIR} CONFIGURE_DEPENDS ${DIR}/* ${DIR}/icons/*)
    list(REMOVE_ITEM files icons)
    if(NOT files)
        message(FATAL_ERROR "no static files in ${DIR}")
    endif()

    set(blobs "")
    set(table "")
    set(paths "")
    set(index 0)
    foreach(name IN LISTS files)
        set(symbol pabochan_static_${index})
        string(APPEND blobs
            "asm(\".pushsection .rodata\\n.balign 16\\n.global ${symbol}\\n.global ${symbol}_end\\n${symbol}:\\n\"\n"
            "    \".incbin \\\"${DIR}/${name}\\\"\\n${symbol}_end:\\n.byte 0\\n.popsection\\n\");\n"
            "extern \"C\" const char ${symbol}[];\n"
            "extern \"C\" const char ${symbol}_end[];\n")
        string(APPEND table "        {\"${name}\", {${symbol}, static_cast<std::size_t>(${symbol}_end - ${symbol})}},\n")
        list(APPEND paths ${DIR}/${name})
        math(EXPR index "${index} + 1")
    endforeach()

    file(CONFIGURE OUTPUT ${OUTPUT} @ONLY CONTENT [[
#include "assets/embedded_files.hpp"

@blobs@
namespace pabochan {

const std::vector<EmbeddedFile>& EmbeddedFiles() {
    static const std::vector<EmbeddedFile> files{
@table@    };
    return files;
}

}  // namespace pabochan
]])
    # The compiler does not report .incbin files as dependencies.
    set_source_files_properties(${OUTPUT} PROPERTIES OBJECT_DEPENDS "${paths}")
endfunction()
